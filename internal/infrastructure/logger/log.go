package logger

import (
	"log/slog"

	slogmulti "github.com/samber/slog-multi"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gopkg.in/natefinch/lumberjack.v2"
)

func GetLogger(cfg config.LoggerConfig) (*slog.Logger, error) {
	loggers := make([]slog.Handler, 0, 2)

	if cfg.Path != "" {
		logFile := &lumberjack.Logger{
			Filename:   cfg.Path,
			MaxSize:    cfg.Size,
			MaxAge:     cfg.Age,
			MaxBackups: cfg.Backups,
			LocalTime:  true,
			Compress:   cfg.Compress,
		}

		loggers = append(loggers, slog.NewJSONHandler(logFile, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}))
	}

	defaultLogger, err := MustInitLogger(cfg.Level)
	if err != nil {
		return nil, err
	}

	loggers = append(loggers, defaultLogger)

	return slog.New(slogmulti.Fanout(loggers...)), nil
}
