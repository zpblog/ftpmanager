package config

type ServerConfig struct {
	Host string `yaml:"host" mapstructure:"host"`
	Port int    `yaml:"port" mapstructure:"port"`
}

type DatabaseConfig struct {
	DSN string `yaml:"dsn" mapstructure:"dsn"`
}

type JWTConfig struct {
	Secret     string `yaml:"secret" mapstructure:"secret"`
	ExpireHours int    `yaml:"expire_hours" mapstructure:"expire_hours"`
}

type EncryptionConfig struct {
	Key string `yaml:"key" mapstructure:"key"`
}

type LogConfig struct {
	Level  string `yaml:"level" mapstructure:"level"`
	Format string `yaml:"format" mapstructure:"format"`
}

type Config struct {
	Server     ServerConfig     `yaml:"server" mapstructure:"server"`
	Database   DatabaseConfig   `yaml:"database" mapstructure:"database"`
	JWT        JWTConfig        `yaml:"jwt" mapstructure:"jwt"`
	Encryption EncryptionConfig `yaml:"encryption" mapstructure:"encryption"`
	Log        LogConfig        `yaml:"log" mapstructure:"log"`
}

func DefaultConfig() Config {
	return Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8021,
		},
		JWT: JWTConfig{
			ExpireHours: 24,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "text",
		},
	}
}
