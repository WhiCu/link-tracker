package logger

import (
	"io"
	"log/slog"

	slogmulti "github.com/samber/slog-multi"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gopkg.in/natefinch/lumberjack.v2"
)

const loggerHandlersCapacity = 2

type nopCloser struct{}

func (nopCloser) Close() error {
	return nil
}

func GetLogger(cfg config.LoggerConfig) (*slog.Logger, io.Closer, error) {
	loggers := make([]slog.Handler, 0, loggerHandlersCapacity)
	var closer io.Closer = nopCloser{}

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
		closer = logFile
	}

	defaultLogger, err := InitLogger(cfg.Level)
	if err != nil {
		_ = closer.Close()
		return nil, nil, err
	}

	loggers = append(loggers, defaultLogger)

	return slog.New(slogmulti.Fanout(loggers...)), closer, nil
}
