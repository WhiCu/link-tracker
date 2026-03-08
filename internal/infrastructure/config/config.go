package config

import "time"

type TelegramServerConfig struct {
	Server     ServerConfig `yaml:"server"`
	Token      string       `env:"TELEGRAM_TOKEN" env-required:"true"`
	WorkerPool struct {
		Workers   int `yaml:"workers" env:"TELEGRAM_WORKERS" env-default:"16"`
		WorkerBuf int `yaml:"worker_buf" env:"TELEGRAM_WORKER_BUF" env-default:"100"`
	} `yaml:"worker_pool"`
	Timeout int          `yaml:"timeout" env:"TELEGRAM_TIMEOUT" env-default:"25"`
	Client  ClientConfig `yaml:"client"`
}

type LoggerConfig struct {
	Level    string `yaml:"level" env:"LOG_LEVEL" env-default:"info"`
	Path     string `yaml:"path" env:"LOG_PATH" env-default:"logs/log.log"`
	Size     int    `yaml:"size" env:"LOG_FILE_SIZE" env-default:"128"`
	Age      int    `yaml:"age" env:"LOG_FILE_AGE" env-default:"7"`
	Backups  int    `yaml:"backups" env:"LOG_FILE_BACKUPS" env-default:"16"`
	Compress bool   `yaml:"compress" env:"LOG_COMPRESS" env-default:"true"`
}

type StorageConfig struct {
}

type Config struct {
	// Server          ServerConfig          `yaml:"server"`
	Storage         StorageConfig         `yaml:"storage"`
	TelegramServer  TelegramServerConfig  `yaml:"telegram_server"`
	Logger          LoggerConfig          `yaml:"logger"`
	DI              DI                    `yaml:"di"`
	ScrapperService ScrapperServiceConfig `yaml:"scrapper_service"`
}

// Dependency Injection
type DI struct {
	StartTimeout time.Duration `yaml:"start_timeout" env:"START_TIMEOUT" env-default:"20s"`
	StopTimeout  time.Duration `yaml:"stop_timeout" env:"STOP_TIMEOUT" env-default:"30s"`
}

type ServerConfig struct {
	Host         string        `yaml:"host" env:"SERVER_HOST" env-default:"0.0.0.0"`
	Port         string        `yaml:"port" env:"SERVER_PORT" env-default:"8080"`
	ReadTimeout  time.Duration `yaml:"read_timeout" env:"SERVER_READ_TIMEOUT" env-default:"10s"`
	WriteTimeout time.Duration `yaml:"write_timeout" env:"SERVER_WRITE_TIMEOUT" env-default:"30s"`
	IdleTimeout  time.Duration `yaml:"idle_timeout" env:"SERVER_IDLE_TIMEOUT" env-default:"30s"`
}

type ScrapperServiceConfig struct {
	Server        ServerConfig        `yaml:"server"`
	Scheduler     SchedulerConfig     `yaml:"scheduler"`
	GitHub        GitHubConfig        `yaml:"github"`
	StackOverflow StackOverflowConfig `yaml:"stackoverflow"`
	Client        ClientConfig        `yaml:"client"`
}

type SchedulerConfig struct {
	Interval      time.Duration `yaml:"interval" env:"SCHEDULER_INTERVAL" env-default:"60s"`
	ClientTimeout time.Duration `yaml:"client_timeout" env:"SCHEDULER_CLIENT_TIMEOUT" env-default:"10s"`
}

type GitHubConfig struct {
	Token string `env:"GITHUB_TOKEN" env-default:""`
}

type StackOverflowConfig struct {
	Token string `env:"STACKOVERFLOW_TOKEN" env-default:""`
}

type ClientConfig struct {
	TargetURL string        `yaml:"target_url" env:"CLIENT_TARGET_URL" env-required:"true"`
	Timeout   time.Duration `yaml:"timeout" env:"CLIENT_TIMEOUT" env-default:"10"`
}

type BotConfig struct {
	TelegramServer TelegramServerConfig `yaml:"telegram_server"`
	Logger         LoggerConfig         `yaml:"logger"`
	DI             DI                   `yaml:"di"`
	Storage        StorageConfig        `yaml:"storage"`
}

type ScrapperConfig struct {
	ScrapperService ScrapperServiceConfig `yaml:"scrapper_service"`
	Logger          LoggerConfig          `yaml:"logger"`
	DI              DI                    `yaml:"di"`
	Storage         StorageConfig         `yaml:"storage"`
}
