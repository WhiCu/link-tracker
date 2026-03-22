package bot

import (
	"fmt"
	"log/slog"
	"net/http"

	grpcclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/client/grpc"
	client "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/client/http"
	grpcserver "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/grpc"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/tg"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.uber.org/fx"
)

func provideTelegramServerConfig(cfg *config.BotConfig) config.TelegramServerConfig {
	return cfg.TelegramServer
}

func provideServerConfig(cfg config.TelegramServerConfig) config.ServerConfig {
	return cfg.Server
}

func provideClientConfig(cfg config.TelegramServerConfig) config.ClientConfig {
	return cfg.Client
}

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
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("client")
		}),
		fx.Provide(provideClientConfig),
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
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("service")
		}),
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
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("tg-bot")
		}),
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
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.With(slog.String("module", "bot")).WithGroup("bot")
		}),
		fx.Provide(provideServerConfig),
		fx.Provide(provideTelegramServerConfig),
		clientModule(clientProvider),
		serviceModule(),
		tgBotModule(serverServiceAs),
		fx.Provide(serverProvider),
		fx.Invoke(New),
	)
}

var HTTPModule = makeModule(provideHTTPClient, new(server.Service), server.New)

var GRPCModule = makeModule(provideGRPCClient, new(grpcserver.Service), grpcserver.New)
