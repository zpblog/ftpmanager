package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ftpmanager/ftpmanager/internal/agent"
	"github.com/ftpmanager/ftpmanager/internal/pkg/config"
	"gopkg.in/yaml.v3"
)

func main() {
	configPath := flag.String("config", "", "配置文件路径")
	once := flag.Bool("once", false, "仅执行一次同步后退出")
	flag.Parse()

	path := resolveConfigPath(*configPath)
	if path == "" {
		path = generateConfig()
		fmt.Println(`
========================================
FTP Manager Agent - 首次运行
========================================

已生成配置文件: ./config.yaml

请编辑 config.yaml 填写以下必填项：
  - server.url: 服务端地址（如 http://192.168.1.100:8021）
  - server.api_key: 在管理平台创建服务器后获取的 API Key

  可选：local.server_id（用于日志，不填时从 API 响应获取）

修改完成后，请再次运行本程序。

========================================`)
		os.Exit(0)
	}

	cfg, err := loadAgentConfig(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	if cfg.Server.APIKey == "" {
		fmt.Fprintf(os.Stderr, "错误: server.api_key 为必填项，请在 config.yaml 中填写\n")
		os.Exit(1)
	}

	a, err := agent.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "启动失败: %v\n", err)
		os.Exit(1)
	}

	if *once {
		if err := a.SyncOnce(); err != nil {
			fmt.Fprintf(os.Stderr, "同步失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("同步完成")
		return
	}

	fmt.Println("FTP Manager Agent 启动，按 Ctrl+C 退出")
	a.Run()
}

func resolveConfigPath(explicit string) string {
	if explicit != "" {
		if _, err := os.Stat(explicit); err == nil {
			return explicit
		}
		return ""
	}
	wd, _ := os.Getwd()
	p := filepath.Join(wd, "config.yaml")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	exe, _ := os.Executable()
	p = filepath.Join(filepath.Dir(exe), "config.yaml")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}

func generateConfig() string {
	cfg := config.DefaultAgentConfig()
	wd, _ := os.Getwd()
	path := filepath.Join(wd, "config.yaml")
	data, _ := yaml.Marshal(cfg)
	os.WriteFile(path, data, 0600)
	return ""
}

func loadAgentConfig(path string) (config.AgentConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return config.AgentConfig{}, err
	}
	cfg := config.DefaultAgentConfig()
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return config.AgentConfig{}, err
	}
	// 去除 api_key 首尾空格，避免复制粘贴导致 401
	cfg.Server.APIKey = strings.TrimSpace(cfg.Server.APIKey)
	return cfg, nil
}
