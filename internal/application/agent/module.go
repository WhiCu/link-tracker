package agent

import (
	"context"
	"fmt"
	"log/slog"

	loadconf "github.com/whicu-modules/config"
	"github.com/whicu-modules/logger"
	client "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/agent/client"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/agent/server"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/agent/service"
	infraai "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/ai"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.uber.org/fx"
)

func provideClient(ctx context.Context, cfg config.KafkaConfig, log *slog.Logger, lc fx.Lifecycle) (*client.Client, error) {
	c, err := client.New(ctx, client.Config{
		Brokers:           cfg.Brokers,
		SchemaRegistryURL: cfg.SchemaRegistryURL,
		Topic:             cfg.SubTopic,
	}, log)
	if err != nil {
		return nil, fmt.Errorf("create agent kafka client: %w", err)
	}

	lc.Append(fx.Hook{
		OnStop: func(_ context.Context) error {
			return c.Close()
		},
	})

	return c, nil
}

func provideSettings(cfg config.AgentConfig) service.Settings {
	return service.Settings{
		StopWords:       cfg.Filter.StopWords,
		ExcludedAuthors: cfg.Filter.ExcludedAuthors,
		MinLength:       cfg.Filter.MinLength,
		Threshold:       cfg.Summarization.Threshold,
	}
}

func provideSummarizer(ctx context.Context, cfg config.AgentConfig, log *slog.Logger) (service.Summarizer, error) {
	if !cfg.AI.Enable {
		log.Info("AI summarization is disabled, using stub summarizer")
		return service.NewStubSummarizer(cfg.Summarization.Threshold), nil
	}

	log.Info("AI", slog.String("model", cfg.AI.Model))
	g, model, err := infraai.New(ctx, cfg.AI)
	if err != nil {
		return nil, fmt.Errorf("create ai summarizer deps: %w", err)
	}
	log.Info("AI summarization is enabled, using real summarizer")
	return service.NewAISummarizer(g, model, cfg.Summarization.Threshold), nil
}

func clientModule() fx.Option {
	return fx.Module(
		"client",
		logger.NewSubLogger("client"),
		fx.Provide(
			fx.Annotate(
				provideClient,
				fx.As(new(service.Client)),
			),
		),
	)
}

func settingsModule() fx.Option {
	return fx.Module(
		"settings",
		fx.Provide(provideSettings),
	)
}

func strategyModule() fx.Option {
	return fx.Module(
		"strategy",
		logger.NewSubLogger("strategy"),
		fx.Provide(provideSummarizer),
		fx.Provide(
			fx.Annotate(
				service.NewStrategy,
				fx.As(new(service.Strategy)),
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
				fx.As(new(server.Service)),
			),
		),
	)
}

func makeModule() fx.Option {
	return fx.Module(
		"agent",
		logger.NewSubLogger("agent"),
		loadconf.NewSubConfig[config.AgentConfig, config.KafkaConfig](),
		settingsModule(),
		clientModule(),
		strategyModule(),
		serviceModule(),
		fx.Provide(server.New),
		fx.Invoke(NewKafka),
	)
}

var KafkaServerModule = makeModule()
