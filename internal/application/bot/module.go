package bot

import (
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

var HTTPModule = fx.Module(
	"bot",
	fx.Decorate(func(log *slog.Logger) *slog.Logger {
		return log.With(slog.String("module", "bot")).WithGroup("bot")
	}),

	fx.Provide(func(cfg config.TelegramServerConfig) config.ServerConfig {
		return cfg.Server
	}),
	fx.Provide(func(cfg *config.BotConfig) config.TelegramServerConfig {
		return cfg.TelegramServer
	}),

	fx.Module("client",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("client")
		}),
		fx.Provide(func(cfg config.TelegramServerConfig) config.ClientConfig {
			return cfg.Client
		}),
		fx.Provide(
			fx.Annotate(
				func(cfg config.ClientConfig, log *slog.Logger) (*client.Client, error) {
					return client.New(log, &http.Client{Timeout: cfg.Timeout}, cfg.TargetURL)
				},
				fx.As(new(service.Client)),
			),
		),
	),

	fx.Module("service",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("service")
		}),
		fx.Provide(
			fx.Annotate(
				service.New,
				fx.As(new(tg.Service)),
			),
		),
	),

	fx.Module("tg-bot",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("tg-bot")
		}),
		fx.Provide(
			fx.Annotate(
				tg.New,
				fx.As(new(server.Service)),
			),
		),
	),

	fx.Provide(server.New),
	fx.Invoke(New),
)

var GRPCModule = fx.Module(
	"bot",
	fx.Decorate(func(log *slog.Logger) *slog.Logger {
		return log.With(slog.String("module", "bot")).WithGroup("bot")
	}),

	fx.Provide(func(cfg config.TelegramServerConfig) config.ServerConfig {
		return cfg.Server
	}),
	fx.Provide(func(cfg *config.BotConfig) config.TelegramServerConfig {
		return cfg.TelegramServer
	}),

	fx.Module("client",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("client")
		}),
		fx.Provide(func(cfg config.TelegramServerConfig) config.ClientConfig {
			return cfg.Client
		}),
		fx.Provide(
			fx.Annotate(
				func(cfg config.ClientConfig, log *slog.Logger) (*grpcclient.Client, error) {
					return grpcclient.New(log, &http.Client{Timeout: cfg.Timeout}, cfg.TargetURL)
				},
				fx.As(new(service.Client)),
			),
		),
	),

	fx.Module("service",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("service")
		}),
		fx.Provide(
			fx.Annotate(
				service.New,
				fx.As(new(tg.Service)),
			),
		),
	),

	fx.Module("tg-bot",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("tg-bot")
		}),
		fx.Provide(
			fx.Annotate(
				tg.New,
				fx.As(new(grpcserver.Service)),
			),
		),
	),

	fx.Provide(grpcserver.New),
	fx.Invoke(New),
)

// var HTTPModule = fx.Module(
// 	"bot-http",
// 	fx.Decorate(func(log *slog.Logger) *slog.Logger {
// 		return log.With(slog.String("module", "bot")).WithGroup("bot")
// 	}),

// 	fx.Provide(func(cfg *config.Config) config.ServerConfig {
// 		return cfg.Server
// 	}),

// 	fx.Module("client",
// 		fx.Decorate(func(log *slog.Logger) *slog.Logger {
// 			return log.WithGroup("client")
// 		}),
// 		fx.Provide(
// 			fx.Annotate(
// 				client.New,
// 				fx.As(new(service.Client)),
// 			),
// 		),
// 	),

// 	fx.Module("service",
// 		fx.Decorate(func(log *slog.Logger) *slog.Logger {
// 			return log.WithGroup("service")
// 		}),
// 		fx.Provide(
// 			fx.Annotate(
// 				service.New,
// 				fx.As(new(server.Service)),
// 			),
// 		),
// 	),

// 	fx.Provide(server.New),
// 	fx.Invoke(NewHTTP),
// )
