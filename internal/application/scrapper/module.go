package scrapper

import (
	"log/slog"
	"net/http"
	"time"

	grpcclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/grpc"
	client "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/storage"
	grpcserver "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/grpc"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	pkgclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client"
	"go.uber.org/fx"
)

var HTTPModule = fx.Module(
	"scrapper",
	fx.Decorate(func(log *slog.Logger) *slog.Logger {
		return log.With(slog.String("module", "scrapper")).WithGroup("scrapper")
	}),

	fx.Provide(func(cfg *config.ScrapperConfig) config.ScrapperServiceConfig {
		return cfg.ScrapperService
	}),
	fx.Provide(func(cfg config.ScrapperServiceConfig) config.ServerConfig {
		return cfg.Server
	}),

	fx.Module("client",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("client")
		}),
		fx.Provide(func(cfg config.ScrapperServiceConfig) config.ClientConfig {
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
	), // Client

	fx.Module("storage",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("storage")
		}),
		fx.Provide(
			fx.Annotate(
				storage.NewStorage,
				fx.As(new(service.Storage)),
			),
		),
	), // Storage

	fx.Module("checker",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("checker")
		}),

		fx.Provide(
			fx.Annotate(
				func(cfg config.ScrapperServiceConfig, log *slog.Logger) *pkgclient.Client {
					client := &http.Client{Timeout: 10 * time.Second} // TODO: добавить конфигурирование таймаута
					return pkgclient.NewClient(cfg.GitHub.Token, cfg.StackOverflow.Token, log, client)
				},
				fx.As(new(service.LinkChecker)),
			),
		),
	), // LinkChecker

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
	fx.Invoke(New),
)

var GRPCModule = fx.Module(
	"scrapper",
	fx.Decorate(func(log *slog.Logger) *slog.Logger {
		return log.With(slog.String("module", "scrapper")).WithGroup("scrapper")
	}),

	fx.Provide(func(cfg *config.ScrapperConfig) config.ScrapperServiceConfig {
		return cfg.ScrapperService
	}),
	fx.Provide(func(cfg config.ScrapperServiceConfig) config.ServerConfig {
		return cfg.Server
	}),

	fx.Module("client",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("client")
		}),
		fx.Provide(func(cfg config.ScrapperServiceConfig) config.ClientConfig {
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
	), // Client

	fx.Module("storage",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("storage")
		}),
		fx.Provide(
			fx.Annotate(
				storage.NewStorage,
				fx.As(new(service.Storage)),
			),
		),
	), // Storage

	fx.Module("checker",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("checker")
		}),

		fx.Provide(
			fx.Annotate(
				func(cfg config.ScrapperServiceConfig, log *slog.Logger) *pkgclient.Client {
					client := &http.Client{Timeout: 10 * time.Second} // TODO: добавить конфигурирование таймаута
					return pkgclient.NewClient(cfg.GitHub.Token, cfg.StackOverflow.Token, log, client)
				},
				fx.As(new(service.LinkChecker)),
			),
		),
	), // LinkChecker

	fx.Module("service",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("service")
		}),
		fx.Provide(
			fx.Annotate(
				service.New,
				fx.As(new(grpcserver.Service)),
			),
		),
	), // Service

	fx.Provide(grpcserver.New), // Server
	fx.Invoke(New),
)
