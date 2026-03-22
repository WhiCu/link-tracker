package di

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

const (
	defaultBotConfigPath      = "config/bot.yaml"
	defaultScrapperConfigPath = "config/scrapper.yaml"
	defaultStartTimeout       = 20 * time.Second
	defaultStopTimeout        = 10 * time.Second
)

func loadConfigWithDefault[T any](defaultPath string) (*T, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("get working directory: %w", err)
	}

	configPath := path.Join(root, defaultPath)
	slog.Debug("loading configuration", slog.String("path", configPath))

	return config.LoadWithDefault[T](configPath)
}

func globalContext(lc fx.Lifecycle) context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	lc.Append(fx.Hook{
		OnStop: func(context.Context) error {
			cancel()
			return nil
		},
	})
	return ctx
}

func buildApp(module fx.Option, configProvider any, loggerConfigProvider any) fx.Option {
	return fx.Options(
		fx.StartTimeout(defaultStartTimeout),
		fx.StopTimeout(defaultStopTimeout),
		fx.Module("config", fx.Provide(configProvider)),
		fx.Module("context", fx.Provide(globalContext)),
		fx.Module(
			"logger",
			fx.Provide(loggerConfigProvider),
			fx.Provide(logger.GetLogger),
		),
		fx.WithLogger(func(logger *slog.Logger) fxevent.Logger {
			return &fxevent.SlogLogger{Logger: logger}
		}),
		module,
	)
}

func BotApp(grpc bool) fx.Option {
	var serverModule fx.Option
	if grpc {
		serverModule = bot.GRPCModule
	} else {
		serverModule = bot.HTTPModule
	}

	return buildApp(
		serverModule,
		func() (*config.BotConfig, error) {
			return loadConfigWithDefault[config.BotConfig](defaultBotConfigPath)
		},
		func(cfg *config.BotConfig) config.LoggerConfig {
			return cfg.Logger
		},
	)
}

func ScrapperApp(grpc bool) fx.Option {

	var serverModule fx.Option
	if grpc {
		serverModule = scrapper.GRPCModule
	} else {
		serverModule = scrapper.HTTPModule
	}

	return buildApp(
		serverModule,
		func() (*config.ScrapperConfig, error) {
			return loadConfigWithDefault[config.ScrapperConfig](defaultScrapperConfigPath)
		},
		func(cfg *config.ScrapperConfig) config.LoggerConfig {
			return cfg.Logger
		},
	)
}
