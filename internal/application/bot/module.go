package bot

import (
	"fmt"
	"log/slog"
	"net/http"

	loadconf "github.com/whicu-modules/config"
	"github.com/whicu-modules/logger"
	grpcclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/client/grpc"
	client "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/client/http"
	grpcserver "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/grpc"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/http"
	kafkaserver "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/kafka"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/tg"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.uber.org/fx"
)

func provideHTTPClient(cfg config.ClientConfig, log *slog.Logger) (*client.Client, error) {
	c, err := client.New(log, &http.Client{Timeout: cfg.Timeout}, cfg.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("create http client: %w", err)
	}

	return c, nil
}

func provideGRPCClient(cfg config.ClientConfig, log *slog.Logger) (*grpcclient.Client, error) {
	c, err := grpcclient.New(log, &http.Client{Timeout: cfg.Timeout}, cfg.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("create grpc client: %w", err)
	}

	return c, nil
}

func clientModule(clientProvider any) fx.Option {
	return fx.Module(
		"client",
		logger.NewSubLogger("client"),
		loadconf.NewSubConfig[config.TelegramServerConfig, config.ClientConfig](),
		fx.Provide(
			fx.Annotate(
				clientProvider,
				fx.As(new(service.Client)),
			),
		),
	)
}

func serviceModule() fx.Option {
	return fx.Module(
		"service",
		logger.NewSubLogger("service"),
		fx.Provide(
			fx.Annotate(
				service.New,
				fx.As(new(tg.Service)),
			),
		),
	)
}

func tgBotModule(serverServiceAs any) fx.Option {
	return fx.Module(
		"tg-bot",
		logger.NewSubLogger("tg-bot"),
		fx.Provide(
			fx.Annotate(
				tg.New,
				fx.As(serverServiceAs),
			),
		),
	)
}

func makeModule(clientProvider any, serverServiceAs any, serverProvider any) fx.Option {
	return fx.Module(
		"bot",
		logger.NewSubLogger("bot"),
		loadconf.NewSubConfig[config.BotConfig, config.TelegramServerConfig](),
		loadconf.NewSubConfig[config.TelegramServerConfig, config.ServerConfig](),
		clientModule(clientProvider),
		serviceModule(),
		tgBotModule(serverServiceAs),
		fx.Provide(serverProvider),
		fx.Invoke(New),
	)
}

func makeKafkaModule(clientProvider any, serverServiceAs any) fx.Option {
	return fx.Module(
		"bot-kafka",
		logger.NewSubLogger("bot"),
		loadconf.NewSubConfig[config.BotConfig, config.TelegramServerConfig](),
		loadconf.NewSubConfig[config.BotConfig, config.KafkaConfig](),
		clientModule(clientProvider),
		serviceModule(),
		tgBotModule(serverServiceAs),
		fx.Provide(kafkaserver.New),
		fx.Invoke(NewKafka),
	)
}

var HTTPModule = makeModule(provideHTTPClient, new(server.Service), server.New)

var GRPCModule = makeModule(provideGRPCClient, new(grpcserver.Service), grpcserver.New)

var KafkaGRPCModule = makeKafkaModule(provideGRPCClient, new(kafkaserver.Service))

var KafkaHTTPModule = makeKafkaModule(provideHTTPClient, new(kafkaserver.Service))
