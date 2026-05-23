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

func provideSimpleStrategySettings(cfg config.AgentConfig, log *slog.Logger) config.FilterConfig {
	log.Debug("AI settings strategy",
		slog.String("stop_words", fmt.Sprintf("%v", cfg.Filter.StopWords)),
		slog.String("excluded_authors", fmt.Sprintf("%v", cfg.Filter.ExcludedAuthors)),
		slog.Int("min_length", cfg.Filter.MinLength),
		slog.String("stop_urls", fmt.Sprintf("%v", cfg.Filter.StopURLs)),
	)
	return cfg.Filter
}

func provideGrouperSettings(cfg config.AgentConfig, log *slog.Logger) config.GroupingConfig {
	log.Debug("Grouper settings",
		slog.Int("window_ms", cfg.Grouping.WindowMs),
	)
	return cfg.Grouping
}

func provideSummarizer(ctx context.Context, cfg config.AgentConfig, log *slog.Logger) (service.Summarizer, error) {
	log.Debug("AI settings summarizer",
		slog.Bool("enable", cfg.AI.Enable),
		slog.String("model", cfg.AI.Model),
		slog.Int("threshold", cfg.Summarization.Threshold),
	)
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
	return service.NewAISummarizer(g, model, cfg.Summarization.Threshold, log.WithGroup("summarizer")), nil
}

func providePrioritizer(cfg config.AgentConfig, log *slog.Logger) service.Prioritizer {
	log.Debug("Prioritizer settings",
		slog.String("high_keywords", fmt.Sprintf("%v", cfg.Prioritization.HighKeywords)),
		slog.String("low_keywords", fmt.Sprintf("%v", cfg.Prioritization.LowKeywords)),
	)
	return service.NewPrioritizer(cfg.Prioritization)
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

func provideGrouper(
	ctx context.Context,
	client service.Client,
	summarizer service.Summarizer,
	prioritizer service.Prioritizer,
	log *slog.Logger,
	cfg config.GroupingConfig,
	lc fx.Lifecycle,
) (*service.Grouper, error) {
	g, err := service.NewGrouper(ctx, client, summarizer, prioritizer, log.WithGroup("grouper"), cfg)
	if err != nil {
		return nil, fmt.Errorf("create grouper: %w", err)
	}

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			g.Start()
			return nil
		},
		OnStop: func(_ context.Context) error {
			g.Stop()
			return nil
		},
	})
	return g, nil
}

func settingsModule() fx.Option {
	return fx.Module(
		"settings",
		fx.Provide(provideSimpleStrategySettings),
		fx.Provide(provideGrouperSettings),
	)
}

func grouperModule() fx.Option {
	return fx.Module(
		"grouper",
		logger.NewSubLogger("grouper"),
		fx.Provide(provideSummarizer),
		fx.Provide(providePrioritizer),
		fx.Provide(provideGrouper),
	)
}

func strategyModule() fx.Option {
	return fx.Module(
		"strategy",
		logger.NewSubLogger("strategy"),
		grouperModule(),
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
