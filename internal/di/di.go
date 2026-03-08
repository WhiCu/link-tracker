package di

import (
	"log/slog"
	"os"
	"path"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"
	inmemory "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/in-memory"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

const defaultConfigPath = "config/config.yaml"

func BotApp(grpc bool) fx.Option {
	var serverModule fx.Option
	if grpc {
		serverModule = bot.GRPCModule
	} else {
		serverModule = bot.HTTPModule
	}
	return fx.Options(
		// Set timeouts for start and stop
		fx.StartTimeout(20*time.Second),
		fx.StopTimeout(10*time.Second),

		// Load configuration
		fx.Module(
			"config",
			fx.Provide(func() (*config.BotConfig, error) {
				root, err := os.Getwd()
				if err != nil {
					return nil, err
				}
				ConfigPath := path.Join(root, defaultConfigPath)
				slog.Debug("loading configuration", slog.String("path", ConfigPath))
				return config.LoadWithDefault[config.BotConfig](ConfigPath)
			}),
		),

		// Set up logger
		fx.Module(
			"logger",
			fx.Provide(func(cfg *config.BotConfig) config.LoggerConfig {
				return cfg.Logger
			}),
			fx.Provide(logger.GetLogger),
		),

		fx.Module("storage",
			fx.Decorate(func(log *slog.Logger) *slog.Logger {
				return log.WithGroup("storage")
			}),
			fx.Provide(inmemory.NewStorage),
		),

		// Set up fx logger to use our slog logger
		fx.WithLogger(func(logger *slog.Logger) fxevent.Logger {
			return &fxevent.SlogLogger{Logger: logger}
		}),

		// // Set up the bot server
		serverModule,
	)
}

func ScrapperApp(grpc bool) fx.Option {

	var serverModule fx.Option
	if grpc {
		serverModule = scrapper.GRPCModule
	} else {
		serverModule = scrapper.HTTPModule
	}

	return fx.Options(
		// Set timeouts for start and stop
		fx.StartTimeout(20*time.Second),
		fx.StopTimeout(10*time.Second),

		// Load configuration
		fx.Module(
			"config",
			fx.Provide(func() (*config.ScrapperConfig, error) {
				root, err := os.Getwd()
				if err != nil {
					return nil, err
				}
				ConfigPath := path.Join(root, defaultConfigPath)
				slog.Debug("loading configuration", slog.String("path", ConfigPath))
				return config.LoadWithDefault[config.ScrapperConfig](ConfigPath)
			}),
		),

		// Set up logger
		fx.Module(
			"logger",
			fx.Provide(func(cfg *config.ScrapperConfig) config.LoggerConfig {
				return cfg.Logger
			}),
			fx.Provide(logger.GetLogger),
		),

		fx.Module("storage",
			fx.Decorate(func(log *slog.Logger) *slog.Logger {
				return log.WithGroup("storage")
			}),
			fx.Provide(inmemory.NewStorage),
		),

		// Set up fx logger to use our slog logger
		fx.WithLogger(func(logger *slog.Logger) fxevent.Logger {
			return &fxevent.SlogLogger{Logger: logger}
		}),

		// Set up the scrapper
		serverModule,
	)
}
