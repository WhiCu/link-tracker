package di

import (
	"context"
	"log/slog"
	"time"

	loadconf "github.com/whicu-modules/config"
	"github.com/whicu-modules/logger"
	logconf "github.com/whicu-modules/logger/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

const (
	defaultBotConfigPath      = "config/bot.yaml"
	defaultScrapperConfigPath = "config/scrapper.yaml"
	defaultStartTimeout       = 20 * time.Second
	defaultStopTimeout        = 10 * time.Second
)

// func loadConfigWithDefault[T any](defaultPath string) (*T, error) {
// 	root, err := os.Getwd()
// 	if err != nil {
// 		return nil, fmt.Errorf("get working directory: %w", err)
// 	}

// 	configPath := path.Join(root, defaultPath)
// 	slog.Debug("loading configuration", slog.String("path", configPath))

// 	return config.LoadWithDefault[T](configPath)
// }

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

func buildApp[config any](module fx.Option) fx.Option {
	return fx.Options(
		fx.StartTimeout(defaultStartTimeout),
		fx.StopTimeout(defaultStopTimeout),
		loadconf.NewConfigModule[config]("config"),
		// fx.Module("config", fx.Provide(configProvider)),
		fx.Module("context", fx.Provide(globalContext)),

		loadconf.NewSubConfig[config, logconf.Config](),
		logger.NewLoggerModule("logger"),

		fx.WithLogger(func(logger *slog.Logger) fxevent.Logger {
			log := &fxevent.SlogLogger{Logger: logger}
			log.UseLogLevel(slog.LevelDebug)
			return log
		}),
		module,
	)
}

func BotApp(grpc bool, kafka bool) fx.Option {
	var serverModule fx.Option
	if kafka {
		serverModule = bot.KafkaModule
	} else if grpc {
		serverModule = bot.GRPCModule
	} else {
		serverModule = bot.HTTPModule
	}

	return buildApp[config.BotConfig](
		serverModule,
	)
}

func ScrapperApp(grpc bool, kafka bool) fx.Option {

	var serverModule fx.Option
	if kafka {
		serverModule = scrapper.KafkaModule
	} else if grpc {
		serverModule = scrapper.GRPCModule
	} else {
		serverModule = scrapper.HTTPModule
	}

	return buildApp[config.ScrapperConfig](
		serverModule,
	)
}
