package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/ftpmanager/ftpmanager/internal/pkg/config"
	"github.com/ftpmanager/ftpmanager/internal/pkg/db"
	"github.com/ftpmanager/ftpmanager/internal/server"
	"github.com/ftpmanager/ftpmanager/internal/server/handler"
	"github.com/spf13/viper"
)

func main() {
	configPath := flag.String("config", "", "配置文件路径")
	port := flag.Int("port", 8021, "监听端口（仅无 config 时生效）")
	flag.Parse()

	cfg, path, setupMode := loadConfig(*configPath)
	if path != "" {
		*configPath = path
	}

	var conn *sql.DB
	if !setupMode {
		var err error
		conn, err = db.Connect(cfg.Database.DSN)
		if err != nil {
			fmt.Fprintf(os.Stderr, "数据库连接失败: %v\n", err)
			os.Exit(1)
		}
		defer conn.Close()
	}

	cp := *configPath
	if cp == "" && path != "" {
		cp = path
	}
	h := handler.New(conn, cfg, cp)
	r := gin.Default()
	server.SetupRoutes(r, h, setupMode)

	p := cfg.Server.Port
	if setupMode {
		p = *port
	}
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, p)
	fmt.Printf("FTP Manager Server 监听 %s\n", addr)
	if setupMode {
		fmt.Println("首次安装模式：请访问 http://<IP>:端口 完成配置")
	}
	r.Run(addr)
}

func loadConfig(explicitPath string) (config.Config, string, bool) {
	tryLoad := func(path string) (config.Config, bool, bool) {
		if err := loadFromFile(path); err != nil {
			return config.Config{}, false, false
		}
		cfg := config.DefaultConfig()
		viper.Unmarshal(&cfg)
		if cfg.Server.Port <= 0 {
			cfg.Server.Port = 8021
		}
		_, dbErr := db.Connect(cfg.Database.DSN)
		return cfg, true, dbErr != nil
	}

	// 1. 显式指定
	if explicitPath != "" {
		if cfg, ok, dbErr := tryLoad(explicitPath); ok {
			return cfg, explicitPath, dbErr
		}
	}

	// 2. 工作目录
	wd, _ := os.Getwd()
	p := filepath.Join(wd, "config.yaml")
	if _, err := os.Stat(p); err == nil {
		if cfg, ok, dbErr := tryLoad(p); ok {
			return cfg, p, dbErr
		}
	}

	// 3. 可执行文件同目录
	exe, _ := os.Executable()
	p = filepath.Join(filepath.Dir(exe), "config.yaml")
	if _, err := os.Stat(p); err == nil {
		if cfg, ok, dbErr := tryLoad(p); ok {
			return cfg, p, dbErr
		}
	}

	// 无 config -> 首次安装
	return config.DefaultConfig(), "", true
}

func loadFromFile(path string) error {
	viper.SetConfigFile(path)
	return viper.ReadInConfig()
}
