package handler

import (
	"database/sql"

	"github.com/ftpmanager/ftpmanager/internal/pkg/config"
)

type Handler struct {
	db         *sql.DB
	cfg        config.Config
	configPath string
}

func New(db *sql.DB, cfg config.Config, configPath string) *Handler {
	return &Handler{db: db, cfg: cfg, configPath: configPath}
}
