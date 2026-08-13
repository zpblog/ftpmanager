package agent

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"github.com/ftpmanager/ftpmanager/internal/pkg/config"
)

type Agent struct {
	cfg    config.AgentConfig
	client *http.Client
	db     *sql.DB
	mu     sync.Mutex
}

type agentConfigResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		ServerID int64 `json:"server_id"`
		Sites    []struct {
			SiteID     int64  `json:"site_id"`
			Abbr       string `json:"abbr"`
			FTPBaseDir string `json:"ftp_base_dir"`
			Users      []struct {
				FTPUsername string `json:"ftp_username"`
				Password    string `json:"password"`
				UID         string `json:"uid"`
				GID         string `json:"gid"`
			} `json:"users"`
		} `json:"sites"`
	} `json:"data"`
}

func New(cfg config.AgentConfig) (*Agent, error) {
	// 初始化 SQLite 缓存
	db, err := sql.Open("sqlite", cfg.Sync.CachePath)
	if err != nil {
		return nil, fmt.Errorf("打开缓存: %w", err)
	}
	db.Exec(`CREATE TABLE IF NOT EXISTS ftp_users (
		ftp_username TEXT PRIMARY KEY,
		site_abbr TEXT NOT NULL,
		ftp_home TEXT NOT NULL,
		password_hash TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`)
	return &Agent{
		cfg:    cfg,
		client: &http.Client{Timeout: 30 * time.Second},
		db:     db,
	}, nil
}

func (a *Agent) SyncOnce() error {
	return a.sync()
}

func (a *Agent) Run() {
	ticker := time.NewTicker(time.Duration(a.cfg.Sync.IntervalSeconds) * time.Second)
	defer ticker.Stop()

	// 立即执行一次
	if err := a.sync(); err != nil {
		fmt.Printf("[同步失败] %v\n", err)
	}

	for range ticker.C {
		if err := a.sync(); err != nil {
			fmt.Printf("[同步失败] %v\n", err)
		}
	}
}

func (a *Agent) sync() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	req, _ := http.NewRequest("GET", strings.TrimSuffix(a.cfg.Server.URL, "/")+"/api/v1/agent/config", nil)
	req.Header.Set("X-API-Key", a.cfg.Server.APIKey)
	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("请求配置失败: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result agentConfigResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}
	if result.Code != 0 {
		if result.Code == 401 {
			return fmt.Errorf("API 返回 401：%s（请确认 config.yaml 中 server.api_key 与平台服务器列表中的 API Key 完全一致）", result.Msg)
		}
		return fmt.Errorf("API 错误: code=%d, msg=%s", result.Code, result.Msg)
	}

	// 收集 API 返回的所有 FTP 用户名
	wantUsers := make(map[string]struct{})
	// 遍历站点和用户，调用 pure-pw
	for _, site := range result.Data.Sites {
		for _, u := range site.Users {
			wantUsers[u.FTPUsername] = struct{}{}
			if err := a.ensureUser(u.FTPUsername, site.FTPBaseDir, u.Password, u.UID); err != nil {
				return err
			}
		}
	}

	// 从本地缓存找出已移除的用户，执行 userdel
	cacheRows, _ := a.db.Query(`SELECT ftp_username FROM ftp_users`)
	if cacheRows != nil {
		for cacheRows.Next() {
			var cached string
			cacheRows.Scan(&cached)
			if _, ok := wantUsers[cached]; !ok {
				a.userdel(cached)
				a.db.Exec(`DELETE FROM ftp_users WHERE ftp_username=?`, cached)
			}
		}
		cacheRows.Close()
	}

	// 更新缓存并 mkdb
	a.db.Exec(`DELETE FROM ftp_users`)
	for _, site := range result.Data.Sites {
		for _, u := range site.Users {
			a.db.Exec(`INSERT OR REPLACE INTO ftp_users (ftp_username, site_abbr, ftp_home, password_hash, updated_at) VALUES (?,?,?,?,?)`,
				u.FTPUsername, site.Abbr, site.FTPBaseDir, "synced", time.Now().Format(time.RFC3339))
		}
	}

	mkdbArgs := []string{"mkdb"}
	if a.cfg.Local.PurePasswdFile != "" {
		mkdbArgs = append([]string{"-f", a.cfg.Local.PurePasswdFile}, mkdbArgs...)
	}
	if err := a.runPurePW(mkdbArgs...); err != nil {
		return fmt.Errorf("pure-pw mkdb: %w", err)
	}
	a.heartbeat("success")
	return nil
}

func (a *Agent) pureArgs() []string {
	if a.cfg.Local.PurePasswdFile != "" {
		return []string{"-f", a.cfg.Local.PurePasswdFile}
	}
	return nil
}

func (a *Agent) runPurePW(args ...string) error {
	cmd := exec.Command(a.cfg.Local.PurePWPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return fmt.Errorf("%w (stderr: %s)", err, msg)
		}
		return err
	}
	return nil
}

func (a *Agent) userdel(ftpUser string) {
	args := append(a.pureArgs(), "userdel", ftpUser, "-m")
	exec.Command(a.cfg.Local.PurePWPath, args...).Run()
}

func (a *Agent) ensureUser(ftpUser, homeDir, password, uid string) error {
	// 优先使用本地配置，API 不传 uid/gid 时使用 ftp_system_user/ftp_system_group
	if uid == "" {
		uid = a.cfg.Local.FTPSystemUser
	}
	gid := a.cfg.Local.FTPSystemGroup
	if gid == "" {
		gid = uid
	}
	// pure-pw 会提示输入两次密码确认，所以发送 password\npassword\n
	stdin := password + "\n" + password + "\n"

	args := append(a.pureArgs(), "useradd", ftpUser, "-u", uid, "-g", gid, "-d", homeDir, "-m")
	cmd := exec.Command(a.cfg.Local.PurePWPath, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		// 用户可能已存在且 uid/gid 不一致，先 userdel 再 useradd 以应用正确配置
		a.userdel(ftpUser)
		cmd3 := exec.Command(a.cfg.Local.PurePWPath, args...)
		cmd3.Stdin = strings.NewReader(stdin)
		cmd3.Stderr = &stderr
		if err3 := cmd3.Run(); err3 != nil {
			// 仍失败则尝试仅修改密码（可能 userdel 未生效或为其他错误）
			passwdArgs := append(a.pureArgs(), "passwd", ftpUser, "-m")
			cmd2 := exec.Command(a.cfg.Local.PurePWPath, passwdArgs...)
			cmd2.Stdin = strings.NewReader(stdin)
			cmd2.Stderr = &stderr
			if err2 := cmd2.Run(); err2 != nil {
				msg := strings.TrimSpace(stderr.String())
				if msg != "" {
					return fmt.Errorf("pure-pw useradd/passwd %s: %w (stderr: %s)", ftpUser, err, msg)
				}
				return fmt.Errorf("pure-pw useradd/passwd %s: %w", ftpUser, err)
			}
		}
	}
	return nil
}

func (a *Agent) heartbeat(status string) {
	body := fmt.Sprintf(`{"sync_status":"%s","sync_at":"%s"}`, status, time.Now().Format(time.RFC3339))
	req, _ := http.NewRequest("POST", strings.TrimSuffix(a.cfg.Server.URL, "/")+"/api/v1/agent/heartbeat", strings.NewReader(body))
	req.Header.Set("X-API-Key", a.cfg.Server.APIKey)
	req.Header.Set("Content-Type", "application/json")
	a.client.Do(req)
}
