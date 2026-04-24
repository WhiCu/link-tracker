package scrapper

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	loadconf "github.com/whicu-modules/config"
	"github.com/whicu-modules/logger"
	grpcclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/grpc"
	client "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/http"
	kafkaclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/kafka"
	storclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/storage"
	grpcserver "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/grpc"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	infstorage "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage"
	pkgclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client"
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

func provideKafkaClient(cfg config.KafkaConfig, log *slog.Logger, lc fx.Lifecycle) (*kafkaclient.Client, error) {
	c, err := kafkaclient.New(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("create kafka client: %w", err)
	}

	lc.Append(fx.Hook{
		OnStop: func(_ context.Context) error {
			return c.Close()
		},
	})

	return c, nil
}

func provideLinkChecker(cfg config.ScrapperServiceConfig, log *slog.Logger) (*pkgclient.Client, error) {
	loc := time.Local
	httpClient := &http.Client{Timeout: cfg.Client.Timeout}
	return pkgclient.NewClient(cfg.GitHub.Token, cfg.StackOverflow.Token, log, httpClient, loc), nil
}

func clientModule(clientProvider any) fx.Option {
	return fx.Module(
		"client",
		logger.NewSubLogger("client"),
		loadconf.NewSubConfig[config.ScrapperServiceConfig, config.ClientConfig](),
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
		logger.NewSubLogger("storage"),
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
		logger.NewSubLogger("checker"),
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
		logger.NewSubLogger("service"),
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
		logger.NewSubLogger("scrapper"),
		loadconf.NewSubConfig[config.ScrapperConfig, config.ScrapperServiceConfig](),
		loadconf.NewSubConfig[config.ScrapperConfig, config.KafkaConfig](),
		loadconf.NewSubConfig[config.ScrapperServiceConfig, config.ServerConfig](),
		loadconf.NewSubConfig[config.ScrapperConfig, config.StorageConfig](),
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

var KafkaModule = makeModule(provideKafkaClient, new(grpcserver.Service), grpcserver.New)
