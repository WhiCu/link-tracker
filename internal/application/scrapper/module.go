package scrapper

import (
	"log/slog"

	client "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/http"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	inmemory "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/in-memory"
	"go.uber.org/fx"
)

var HTTPModule = fx.Module(
	"scrapper",
	fx.Decorate(func(log *slog.Logger) *slog.Logger {
		return log.With(slog.String("module", "scrapper")).WithGroup("scrapper")
	}),

	fx.Provide(func(cfg *config.Config) config.ServerConfig {
		return cfg.Server
	}),

	fx.Module("storage",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("storage")
		}),
		fx.Provide(
			fx.Annotate(
				inmemory.NewStorage,
				fx.As(new(service.Storage)),
			),
		),
	), // Storage

	fx.Module("client",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("client")
		}),
		fx.Provide(
			fx.Annotate(
				client.New,
				fx.As(new(service.Client)),
			),
		),
	), // Client

	fx.Module("service",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("service")
		}),
		fx.Provide(
			fx.Annotate(
				service.New,
				fx.As(new(server.Service)),
			),
		),
	), // Service

	fx.Provide(server.New), // Server
	fx.Invoke(New),         // Lifecycle hooks for server
)
