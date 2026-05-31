package bot

import (
	"fmt"
	"log/slog"

	"github.com/samber/lo"
	loadconf "github.com/whicu-modules/config"
	"github.com/whicu-modules/logger"
	grpcclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/client/grpc"
	client "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/client/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/metrics"
	grpcserver "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/grpc"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/http"
	kafkaserver "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/kafka"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/tg"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/telegram"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/telemetry"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/transport"
	"go.uber.org/fx"
)

func provideHTTPClient(cfg config.ClientConfig, log *slog.Logger) (*client.Client, error) {
	httpClient, err := transport.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("create transport client: %w", err)
	}

	c, err := client.New(log, httpClient, cfg.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("create http client: %w", err)
	}

	return c, nil
}

func provideGRPCClient(cfg config.ClientConfig, log *slog.Logger) (*grpcclient.Client, error) {
	httpClient, err := transport.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("create transport client: %w", err)
	}

	c, err := grpcclient.New(log, httpClient, cfg.TargetURL)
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

func tgBotModule(serverServiceAs ...any) fx.Option {
	return fx.Module(
		"tg-bot",
		logger.NewSubLogger("tg-bot"),
		fx.Provide(tg.New),
		fx.Provide(
			lo.Map(serverServiceAs, func(serviceAs any, _ int) any {
				return fx.Annotate(
					func(s *telegram.Bot) *telegram.Bot { return s },
					fx.As(serviceAs),
				)
			})...,
		),
	)
}

func makeModule(clientProvider any, serverProvider any, serverServiceAs any) fx.Option {
	return fx.Module(
		"bot",
		logger.NewSubLogger("bot"),
		loadconf.NewSubConfig[config.BotConfig, config.TelegramServerConfig](),
		loadconf.NewSubConfig[config.TelegramServerConfig, config.ServerConfig](),
		loadconf.NewSubConfig[config.BotConfig, config.TelemetryConfig](),
		clientModule(clientProvider),
		serviceModule(),
		tgBotModule(serverServiceAs),
		fx.Provide(
			metrics.NewBotMetrics,
			telemetry.New,
		),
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
		loadconf.NewSubConfig[config.BotConfig, config.TelemetryConfig](),
		clientModule(clientProvider),
		serviceModule(),
		tgBotModule(serverServiceAs),
		fx.Invoke(telemetry.New),
		fx.Provide(metrics.NewBotMetrics),
		fx.Provide(kafkaserver.New),
		fx.Invoke(NewKafka),
	)
}

func makeKafkaCombinedModule(clientProvider any, serverProvider any, serverServiceAs any) fx.Option {
	return fx.Module(
		"bot-kafka-combined",
		logger.NewSubLogger("bot-kafka-combined"),
		loadconf.NewSubConfig[config.BotConfig, config.TelegramServerConfig](),
		loadconf.NewSubConfig[config.TelegramServerConfig, config.ServerConfig](),
		loadconf.NewSubConfig[config.BotConfig, config.KafkaConfig](),
		loadconf.NewSubConfig[config.BotConfig, config.TelemetryConfig](),

		clientModule(clientProvider),
		serviceModule(),

		tgBotModule(serverServiceAs, new(kafkaserver.Service)),
		fx.Provide(
			metrics.NewBotMetrics,
			telemetry.New,
		),

		fx.Provide(serverProvider),
		fx.Provide(kafkaserver.New),

		fx.Invoke(New),
		fx.Invoke(NewKafka),
	)
}

var HTTPModule = makeModule(provideHTTPClient, server.New, new(server.Service))

var GRPCModule = makeModule(provideGRPCClient, grpcserver.New, new(grpcserver.Service))

var KafkaGRPCModule = makeKafkaModule(provideGRPCClient, new(kafkaserver.Service)) // main

var KafkaHTTPModule = makeKafkaModule(provideHTTPClient, new(kafkaserver.Service))

var KafkaHTTPCombinedModule = makeKafkaCombinedModule(provideHTTPClient, server.New, new(server.Service))
