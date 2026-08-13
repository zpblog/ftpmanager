package setup

import (
	"database/sql"
	"embed"
	"fmt"
	"strings"

	"github.com/ftpmanager/ftpmanager/internal/pkg/crypto"
	"github.com/ftpmanager/ftpmanager/internal/pkg/db"
)

//go:embed init.sql
var schemaFS embed.FS

type SetupRequest struct {
	DBHost     string `json:"db_host" binding:"required"`
	DBUser     string `json:"db_user" binding:"required"`
	DBPassword string `json:"db_password"`
	DBName     string `json:"db_name" binding:"required"`
	Port       int    `json:"port"`
	JWTSecret  string `json:"jwt_secret"`
	EncryptKey string `json:"encrypt_key"`
	AdminUser  string `json:"admin_user" binding:"required"`
	AdminPass  string `json:"admin_pass" binding:"required,min=6"`
}

type InitResult struct {
	DSN        string
	JWTSecret  string
	EncryptKey string
}

func InitDatabase(req SetupRequest) (*InitResult, error) {
	// 连接无数据库，创建库
	noDBDSN := fmt.Sprintf("%s:%s@tcp(%s)/?charset=utf8mb4&parseTime=True&loc=Local",
		req.DBUser, req.DBPassword, req.DBHost)
	conn, err := sql.Open("mysql", noDBDSN)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	defer conn.Close()

	if err := db.CreateDatabase(conn, req.DBName); err != nil {
		return nil, fmt.Errorf("创建数据库失败: %w", err)
	}

	// 连接目标数据库
	dsn := db.BuildDSN(req.DBHost, req.DBUser, req.DBPassword, req.DBName)
	dbConn, err := db.Connect(dsn)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	defer dbConn.Close()

	// 执行建表
	schema, _ := schemaFS.ReadFile("init.sql")
	statements := splitSQL(string(schema))
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := dbConn.Exec(stmt); err != nil {
			return nil, fmt.Errorf("执行 SQL 失败: %w", err)
		}
	}

	// 生成密钥
	jwtSecret := req.JWTSecret
	if jwtSecret == "" || len(jwtSecret) < 32 {
		jwtSecret = crypto.GenJWTSecret()
	}
	encryptKey := req.EncryptKey
	if encryptKey == "" || len(encryptKey) != 64 {
		encryptKey = crypto.GenEncryptionKey()
	}

	// 创建管理员
	passHash, _ := crypto.HashPassword(req.AdminPass)
	passSync, _ := crypto.EncryptPassword(req.AdminPass, encryptKey)
	_, err = dbConn.Exec(
		`INSERT INTO users (username, password_hash, password_sync, role, display_name) VALUES (?, ?, ?, 'super_admin', ?)`,
		req.AdminUser, passHash, passSync, req.AdminUser,
	)
	if err != nil {
		return nil, fmt.Errorf("创建管理员失败: %w", err)
	}

	return &InitResult{DSN: dsn, JWTSecret: jwtSecret, EncryptKey: encryptKey}, nil
}

func splitSQL(s string) []string {
	var result []string
	var current strings.Builder
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "--") {
			continue
		}
		current.WriteString(line)
		current.WriteByte(' ')
		if strings.HasSuffix(line, ";") {
			stmt := strings.TrimSpace(current.String())
			if stmt != ";" && stmt != "" {
				result = append(result, stmt)
			}
			current.Reset()
		}
	}
	if current.Len() > 0 {
		stmt := strings.TrimSpace(current.String())
		if stmt != "" {
			result = append(result, stmt)
		}
	}
	return result
}

func TestConnection(req SetupRequest) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/?charset=utf8mb4",
		req.DBUser, req.DBPassword, req.DBHost)
	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("连接失败: %w", err)
	}
	defer conn.Close()
	return conn.Ping()
}
