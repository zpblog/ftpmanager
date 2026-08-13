package db

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

// ensureCharset 确保 DSN 包含 charset=utf8mb4，避免中文等 Unicode 保存失败
func ensureCharset(dsn string) string {
	dsn = strings.TrimSpace(dsn)
	lower := strings.ToLower(dsn)
	if strings.Contains(lower, "charset=") {
		return dsn
	}
	if strings.Contains(dsn, "?") {
		return dsn + "&charset=utf8mb4&parseTime=True&loc=Local"
	}
	return dsn + "?charset=utf8mb4&parseTime=True&loc=Local"
}

func Connect(dsn string) (*sql.DB, error) {
	dsn = ensureCharset(dsn)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping mysql: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	return db, nil
}

func CreateDatabase(db *sql.DB, name string) error {
	_, err := db.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", name))
	return err
}

func buildDSN(host, user, password, dbName string) string {
	// user:password@tcp(host)/dbname?charset=utf8mb4&parseTime=True&loc=Local
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, password, host, dbName)
}

func BuildDSN(host, user, password, dbName string) string {
	return buildDSN(host, user, password, dbName)
}
