package di

import (
	"log/slog"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

func App() fx.Option {
	return fx.Options(
		// Set timeouts for start and stop
		fx.StartTimeout(20*time.Second),
		fx.StopTimeout(30*time.Second),

		// Load configuration
		fx.Module(
			"config",
			fx.Provide(fx.Private, config.Load),
			fx.Provide(func(cfg *config.Config) config.DI {
				return cfg.DI
			}),
			fx.Provide(func(cfg *config.Config) config.LoggerConfig {
				return cfg.Logger
			}),
			fx.Provide(func(cfg *config.Config) config.TelegramServerConfig {
				return cfg.TelegramServer
			}),
		),

		// Set up logger
		fx.Module(
			"logger",
			fx.Provide(logger.GetLogger),
		),

		// Set up fx logger to use our slog logger
		fx.WithLogger(func(logger *slog.Logger) fxevent.Logger {
			return &fxevent.SlogLogger{Logger: logger}
		}),

		// Set up the bot server
		fx.Module(
			"bot",
			fx.Decorate(func(log *slog.Logger) *slog.Logger {
				return log.With(slog.String("module", "bot")).WithGroup("bot")
			}),
			fx.Provide(bot.NewServer),
			fx.Invoke(func(_ *bot.Server) {}),
		),
	)
}
