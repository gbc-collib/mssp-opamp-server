package config

import (
	"gopkg.in/yaml.v3"
	"os"
	"time"
)

type ServerConfig struct {
	Server   ServerSettings   `yaml:"server"`
	Database DatabaseSettings `yaml:"database"`
	Auth     AuthSettings     `yaml:"auth"`
	Logging  LoggingSettings  `yaml:"logging"`
	Agent    AgentSettings    `yaml:"agent"`
}

type ServerSettings struct {
	HTTPPort      int `yaml:"http_port"`
	OpAMPWSPort   int `yaml:"opamp_ws_port"`
	OpAMPHTTPPort int `yaml:"opamp_http_port"`
}

type DatabaseSettings struct {
	DSN          string        `yaml:"dsn"`
	MaxRetries   int           `yaml:"max_retries"`
	RetryBackoff time.Duration `yaml:"retry_backoff"`
}

type AuthSettings struct {
	JWTSecret       string        `yaml:"jwt_secret"`
	TokenExpiration time.Duration `yaml:"token_expiration"`
}

type LoggingSettings struct {
	Level string `yaml:"level"` // debug, info, warn, error
}

type AgentSettings struct {
	StaleTimeout time.Duration `yaml:"stale_timeout"`
}

func Load(configPath *string) (ServerConfig, error) {
	var cfg ServerConfig
	data, err := os.ReadFile(*configPath)
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}
