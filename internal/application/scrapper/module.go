package scrapper

import (
	"fmt"
	"log/slog"
	"net/http"

	grpcclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/grpc"
	client "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/http"
	storclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/storage"
	grpcserver "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/grpc"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	infstorage "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage"
	pkgclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client"
	"go.uber.org/fx"
)

func provideScrapperServiceConfig(cfg *config.ScrapperConfig) config.ScrapperServiceConfig {
	return cfg.ScrapperService
}

func provideServerConfig(cfg config.ScrapperServiceConfig) config.ServerConfig {
	return cfg.Server
}

func provideStorageConfig(cfg *config.ScrapperConfig) config.StorageConfig {
	return cfg.Storage
}

func provideClientConfig(cfg config.ScrapperServiceConfig) config.ClientConfig {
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

func provideLinkChecker(cfg config.ScrapperServiceConfig, log *slog.Logger) *pkgclient.Client {
	httpClient := &http.Client{Timeout: cfg.Client.Timeout}
	return pkgclient.NewClient(cfg.GitHub.Token, cfg.StackOverflow.Token, log, httpClient)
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

func storageModule() fx.Option {
	return fx.Module(
		"storage",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("storage")
		}),
		fx.Provide(infstorage.NewStorage),
		fx.Provide(storclient.NewStorage),
		fx.Provide(
			fx.Annotate(
				func(s *storclient.Storage) service.Storage { return s },
			),
			fx.Annotate(
				func(s *storclient.Storage) service.SchedulerStorage { return s },
			),
		),
	)
}

func checkerModule() fx.Option {
	return fx.Module(
		"checker",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("checker")
		}),
		fx.Provide(
			fx.Annotate(
				provideLinkChecker,
				fx.As(new(service.LinkChecker)),
			),
		),
	)
}

func serviceModule(serviceAs any) fx.Option {
	return fx.Module(
		"service",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("service")
		}),
		fx.Provide(
			fx.Annotate(
				service.New,
				fx.As(serviceAs),
			),
		),
	)
}

func makeModule(clientProvider any, serviceAs any, serverProvider any) fx.Option {
	return fx.Module(
		"scrapper",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.With(slog.String("module", "scrapper")).WithGroup("scrapper")
		}),
		fx.Provide(provideScrapperServiceConfig),
		fx.Provide(provideServerConfig),
		fx.Provide(provideStorageConfig),
		clientModule(clientProvider),
		storageModule(),
		checkerModule(),
		serviceModule(serviceAs),
		fx.Provide(serverProvider),
		fx.Invoke(New),
	)
}

var HTTPModule = makeModule(provideHTTPClient, new(server.Service), server.New)

var GRPCModule = makeModule(provideGRPCClient, new(grpcserver.Service), grpcserver.New)
