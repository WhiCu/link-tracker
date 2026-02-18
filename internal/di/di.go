package di

import (
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain/config"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

func App() fx.Option {
	return fx.Options(
		fx.Module(
			"configuration",
			fx.Provide(config.Load),
			fx.Provide(func(cfg *config.Config) config.LoggerConfig {
				return cfg.Logger
			}),
			fx.Provide(func(cfg *config.Config) config.ServerConfig {
				return cfg.TelegramServer
			}),
		),

		fx.Module(
			"logging",
			fx.Provide(logger.GetLogger),
		),

		fx.WithLogger(func(logger *slog.Logger) fxevent.Logger {
			return &fxevent.SlogLogger{Logger: logger}
		}),

		fx.Module(
			"bot",
		),

		StopFxModule(),
	)
}
