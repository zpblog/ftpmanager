package model

import "time"

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	PasswordSync []byte    `json:"-"`
	Role         string    `json:"role"`
	DisplayName  string    `json:"display_name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Server struct {
	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	Host              string     `json:"host"`
	APIKey            string     `json:"api_key"`
	LastHeartbeatAt   *time.Time `json:"last_heartbeat_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type Site struct {
	ID          int64     `json:"id"`
	ServerID    int64     `json:"server_id"`
	Name        string    `json:"name"`
	Abbr        string    `json:"abbr"`
	FTPBaseDir  string    `json:"ftp_base_dir"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ServerName  string    `json:"server_name,omitempty"`
}

type UserSite struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	SiteID    int64     `json:"site_id"`
	CreatedAt time.Time `json:"created_at"`
}

type UserSiteDetail struct {
	SiteID      int64  `json:"site_id"`
	SiteName    string `json:"site_name"`
	SiteAbbr    string `json:"site_abbr"`
	FTPUsername string `json:"ftp_username"`
}
