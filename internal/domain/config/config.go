package config

type TelegramServerConfig struct {
	Token      string `env:"TELEGRAM_TOKEN" env-required:"true"`
	WorkerPool struct {
		Workers   int `yaml:"workers" env:"TELEGRAM_WORKERS" env-default:"16"`
		WorkerBuf int `yaml:"worker_buf" env:"TELEGRAM_WORKER_BUF" env-default:"100"`
	} `yaml:"worker_pool"`
}

type LoggerConfig struct {
	Level    string `yaml:"level" env:"LOG_LEVEL" env-default:"info"`
	Path     string `yaml:"path" env:"LOG_PATH" env-default:"logs/log.log"`
	Size     int    `yaml:"size" env:"LOG_FILE_SIZE" env-default:"128"`
	Age      int    `yaml:"age" env:"LOG_FILE_AGE" env-default:"7"`
	Backups  int    `yaml:"backups" env:"LOG_FILE_BACKUPS" env-default:"16"`
	Compress bool   `yaml:"compress" env:"LOG_COMPRESS" env-default:"true"`
}

type Config struct {
	TelegramServer TelegramServerConfig `yaml:"telegram_server"`
	Logger         LoggerConfig         `yaml:"logger"`
}
