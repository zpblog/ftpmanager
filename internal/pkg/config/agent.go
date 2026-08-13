package config

type AgentServerConfig struct {
	URL    string `yaml:"url" mapstructure:"url"`
	APIKey string `yaml:"api_key" mapstructure:"api_key"`
}

type AgentLocalConfig struct {
	ServerID        int64  `yaml:"server_id" mapstructure:"server_id"`
	ServerName      string `yaml:"server_name" mapstructure:"server_name"`
	PurePWPath      string `yaml:"pure_pw_path" mapstructure:"pure_pw_path"`
	PurePasswdFile  string `yaml:"pure_passwd_file" mapstructure:"pure_passwd_file"`  // 可选，passwd 文件路径，用于 -f 参数（不同安装路径不同）
	FTPSystemUser   string `yaml:"ftp_system_user" mapstructure:"ftp_system_user"`
	FTPSystemGroup  string `yaml:"ftp_system_group" mapstructure:"ftp_system_group"`
}

type AgentSyncConfig struct {
	IntervalSeconds    int    `yaml:"interval_seconds" mapstructure:"interval_seconds"`
	RetryIntervalSeconds int  `yaml:"retry_interval_seconds" mapstructure:"retry_interval_seconds"`
	CachePath         string `yaml:"cache_path" mapstructure:"cache_path"`
}

type AgentConfig struct {
	Server AgentServerConfig `yaml:"server" mapstructure:"server"`
	Local  AgentLocalConfig  `yaml:"local" mapstructure:"local"`
	Sync   AgentSyncConfig   `yaml:"sync" mapstructure:"sync"`
	Log    LogConfig         `yaml:"log" mapstructure:"log"`
}

func DefaultAgentConfig() AgentConfig {
	return AgentConfig{
		Server: AgentServerConfig{
			URL: "http://127.0.0.1:8021",
		},
		Local: AgentLocalConfig{
			ServerID:      0,
			PurePWPath:    "/usr/local/pureftpd/bin/pure-pw",
			FTPSystemUser:  "www",
			FTPSystemGroup: "www",
		},
		Sync: AgentSyncConfig{
			IntervalSeconds:      300,
			RetryIntervalSeconds: 60,
			CachePath:            "./cache.db",
		},
		Log: LogConfig{
			Level:  "info",
			Format: "text",
		},
	}
}
