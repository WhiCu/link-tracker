package scrapper

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	loadconf "github.com/whicu-modules/config"
	"github.com/whicu-modules/logger"
	fallbackclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/fallback-client"
	grpcclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/grpc"
	httpclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/http"
	kafkaclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/kafka"
	storclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/storage"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/metrics"
	grpcserver "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/grpc"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	infcache "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/cache"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	infstorage "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/telemetry"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/transport"
	pkgclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client"
	"go.uber.org/fx"
)

func provideFallbackHTTPClient(
	ctx context.Context,
	clientCfg config.ClientConfig,
	kafkaCfg config.KafkaConfig,
	log *slog.Logger,
	lc fx.Lifecycle,
	metrics *metrics.ScrapperMetrics,
) (service.Client, error) {
	httpClient, err := provideHTTPClient(clientCfg, log)
	if err != nil {
		return nil, fmt.Errorf("create primary http client for fallback: %w", err)
	}
	kafkaCli, err := provideKafkaClient(ctx, kafkaCfg, log, lc, metrics)
	if err != nil {
		return nil, fmt.Errorf("create fallback kafka client: %w", err)
	}

	return fallbackclient.NewFallbackClient(httpClient, kafkaCli, log), nil
}

func provideHTTPClient(cfg config.ClientConfig, log *slog.Logger) (*httpclient.Client, error) {
	client, err := transport.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("create transport client: %w", err)
	}

	c, err := httpclient.New(log, client, cfg.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("create http client: %w", err)
	}

	return c, nil
}

func provideGRPCClient(cfg config.ClientConfig, log *slog.Logger) (*grpcclient.Client, error) {
	client, err := transport.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("create transport client: %w", err)
	}

	c, err := grpcclient.New(log, client, cfg.TargetURL)
	if err != nil {
		return nil, fmt.Errorf("create grpc client: %w", err)
	}

	return c, nil
}

func provideKafkaClient(ctx context.Context, cfg config.KafkaConfig, log *slog.Logger, lc fx.Lifecycle, metrics *metrics.ScrapperMetrics) (*kafkaclient.Client, error) {
	c, err := kafkaclient.New(ctx, cfg, log, metrics)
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

func provideValkeyLinksCache(cfg config.ValkeyCacheConfig, log *slog.Logger, lc fx.Lifecycle) (service.LinksCache, error) {
	if !cfg.Enabled {
		log.Debug("links cache disabled")
		return infcache.NopLinksCache{}, nil
	}
	if cfg.CSC {
		cache, err := infcache.NewValkeyLinksCSC(cfg.KeyPrefix, cfg.TTL, cfg.Addresses...)
		if err != nil {
			return nil, fmt.Errorf("create valkey csc: %w", err)
		}
		log.Debug("links cache created with CSC", slog.Bool("enabled", cache != nil))

		lc.Append(fx.Hook{
			OnStop: func(_ context.Context) error {
				cache.Close()
				return nil
			},
		})

		return cache, nil
	}
	cache, err := infcache.NewValkeyLinksCache(cfg.KeyPrefix, cfg.TTL, cfg.Addresses...)
	if err != nil {
		return nil, fmt.Errorf("create valkey cache: %w", err)
	}
	log.Debug("links cache created without CSC", slog.Bool("enabled", cache != nil))

	lc.Append(fx.Hook{
		OnStop: func(_ context.Context) error {
			cache.Close()
			return nil
		},
	})

	return cache, nil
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
			fx.Annotate(
				func(s *storclient.Storage) service.OutboxStorage { return s },
			),
		),
	)
}

func strategyModule(useOutbox bool) fx.Option {
	if useOutbox {
		return fx.Module(
			"strategy",
			logger.NewSubLogger("strategy"),
			fx.Provide(
				fx.Annotate(
					service.NewOutboxUpdateStrategy,
					fx.As(new(service.UpdateStrategy)),
				),
			),
		)
	}

	return fx.Module(
		"strategy",
		logger.NewSubLogger("strategy"),
		fx.Provide(
			fx.Annotate(
				service.NewSimpleUpdateStrategy,
				fx.As(new(service.UpdateStrategy)),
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
		loadconf.NewSubConfig[config.ScrapperConfig, config.ValkeyCacheConfig](),
		fx.Provide(
			provideValkeyLinksCache,
			fx.Annotate(
				service.New,
				fx.As(serviceAs),
			),
		),
	)
}

func makeModule(clientProvider any, serviceAs any, serverProvider any, useOutbox bool) fx.Option {
	return fx.Module(
		"scrapper",
		logger.NewSubLogger("scrapper"),
		loadconf.NewSubConfig[config.ScrapperConfig, config.ScrapperServiceConfig](),
		loadconf.NewSubConfig[config.ScrapperConfig, config.KafkaConfig](),
		loadconf.NewSubConfig[config.ScrapperServiceConfig, config.ServerConfig](),
		loadconf.NewSubConfig[config.ScrapperConfig, config.StorageConfig](),
		loadconf.NewSubConfig[config.ScrapperConfig, config.TelemetryConfig](),
		clientModule(clientProvider),
		storageModule(),
		checkerModule(),
		strategyModule(useOutbox),
		serviceModule(serviceAs),

		fx.Invoke(telemetry.New),
		fx.Provide(metrics.NewScrapperMetrics),
		fx.Provide(serverProvider),
		fx.Invoke(New),
	)
}

var HTTPModule = makeModule(provideHTTPClient, new(server.Service), server.New, false)

var GRPCModule = makeModule(provideGRPCClient, new(grpcserver.Service), grpcserver.New, false)

var KafkaGRPCModule = makeModule(provideKafkaClient, new(grpcserver.Service), grpcserver.New, true) // main

var KafkaHTTPModule = makeModule(provideKafkaClient, new(server.Service), server.New, true)

var FallbackHTTPModule = makeModule(provideFallbackHTTPClient, new(server.Service), server.New, true)
