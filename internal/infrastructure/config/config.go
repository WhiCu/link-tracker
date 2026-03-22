package config

import (
	"net"
	"time"
)

type TelegramServerConfig struct {
	Server         ServerConfig  `yaml:"server"`
	Token          string        `env:"TELEGRAM_TOKEN" env-required:"true"`
	WorkerPool     WorkerPool    `yaml:"worker_pool"`
	Timeout        int           `yaml:"timeout" env:"TELEGRAM_TIMEOUT" env-default:"25"`
	ContextTimeout time.Duration `yaml:"context_timeout" env:"TELEGRAM_CONTEXT_TIMEOUT" env-default:"5s"`
	Client         ClientConfig  `yaml:"client"`
}

type WorkerPool struct {
	Workers   int `yaml:"workers" env:"WORKER_POOL_WORKERS" env-default:"64"`
	WorkerBuf int `yaml:"worker_buf" env:"WORKER_POOL_WORKER_BUF" env-default:"256"`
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
	AccessType      string        `yaml:"access_type" env:"DB_ACCESS_TYPE" env-default:"INMEMORY"`
	MigrationsDir   string        `yaml:"migrations_dir" env:"DB_MIGRATIONS_DIR" env-default:"migrations"`
	Host            string        `yaml:"host" env:"DB_HOST" env-default:"localhost"`
	Port            string        `yaml:"port" env:"DB_PORT" env-default:"5432"`
	User            string        `yaml:"user" env:"DB_USER" env-default:"user"`
	Pass            string        `yaml:"pass" env:"DB_PASS" env-default:"password"`
	Name            string        `yaml:"name" env:"DB_NAME" env-default:"link-tracker"`
	Insecure        bool          `yaml:"insecure" env:"DB_INSECURE" env-default:"true"`
	ReadTimeout     time.Duration `yaml:"read_timeout" env:"STORAGE_READ_TIMEOUT" env-default:"10s"`
	WriteTimeout    time.Duration `yaml:"write_timeout" env:"STORAGE_WRITE_TIMEOUT" env-default:"30s"`
	MaxOpenConns    int           `yaml:"max_open_conns" env:"DB_MAX_OPEN_CONNS" env-default:"16"`
	MaxIdleConns    int           `yaml:"max_idle_conns" env:"DB_MAX_IDLE_CONNS" env-default:"16"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" env:"DB_CONN_MAX_LIFETIME" env-default:"30s"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time" env:"DB_CONN_MAX_IDLE_TIME" env-default:"30s"`
}

func (c StorageConfig) HostPort() string {
	return net.JoinHostPort(c.Host, c.Port)
}

func (c StorageConfig) DSN() string {
	sslmode := "require"
	if c.Insecure {
		sslmode = "disable"
	}
	return "postgres://" + c.User + ":" + c.Pass + "@" + c.Host + ":" + c.Port + "/" + c.Name + "?sslmode=" + sslmode
}

// DI stores dependency injection lifecycle configuration.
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

func (c ServerConfig) HostPort() string {
	return net.JoinHostPort(c.Host, c.Port)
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
	ClientTimeout time.Duration `yaml:"client_timeout" env:"SCHEDULER_CLIENT_TIMEOUT" env-default:"60s"`
	PageSize      int           `yaml:"page_size" env:"SCHEDULER_PAGE_SIZE" env-default:"500"`
	WorkerPool    WorkerPool    `yaml:"worker_pool"`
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
