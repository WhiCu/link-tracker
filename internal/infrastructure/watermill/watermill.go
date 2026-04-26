package watermill

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/IBM/sarama"
	wm "github.com/ThreeDotsLabs/watermill"
	kafka "github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/dgraph-io/ristretto/v2"
	"github.com/eko/gocache/lib/v4/cache"
	"github.com/eko/gocache/lib/v4/store"
	ristretto_store "github.com/eko/gocache/store/ristretto/v4"
)

const (
	Backoff    = 500 * time.Millisecond
	NewTimeout = 10 * time.Second
)

var KafkaMarshaler = kafka.DefaultMarshaler{}

var CQRSMarshaler = cqrs.JSONMarshaler{GenerateName: cqrs.StructName}

func NewWatermillLogger(log *slog.Logger) wm.LoggerAdapter {
	if log == nil {
		log = slog.Default()
	}

	return wm.NewSlogLoggerWithLevelMapping(log, map[slog.Level]slog.Level{
		slog.LevelInfo: slog.LevelDebug,
	})
}

func NewSaramaConfig() *sarama.Config {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V3_6_0_0

	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Retry.Max = 5
	cfg.Producer.Return.Successes = true
	cfg.Producer.Return.Errors = true

	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest
	cfg.Consumer.Offsets.AutoCommit.Enable = false

	cfg.Metadata.Retry.Max = 15
	cfg.Metadata.Retry.Backoff = Backoff

	cfg.Admin.Retry.Max = 15
	cfg.Admin.Retry.Backoff = Backoff

	cfg.Net.DialTimeout = NewTimeout
	cfg.Net.ReadTimeout = NewTimeout
	cfg.Net.WriteTimeout = NewTimeout

	return cfg
}

func NewEventBus(
	topic string,
	publisher message.Publisher,
	marshaler cqrs.CommandEventMarshaler,
) (*cqrs.EventBus, error) {
	eventBus, err := cqrs.NewEventBusWithConfig(
		publisher,
		cqrs.EventBusConfig{
			GeneratePublishTopic: func(_ cqrs.GenerateEventPublishTopicParams) (string, error) {
				return topic, nil
			},
			Marshaler: marshaler,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create event bus: %w", err)
	}

	return eventBus, nil
}

func NewWatermillRouter(log wm.LoggerAdapter) (*message.Router, error) {
	router, err := message.NewRouter(message.RouterConfig{}, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create router: %w", err)
	}
	router.AddMiddleware(middleware.Recoverer)

	return router, nil
}

type RetryConfig struct {
	MaxRetries      int
	Multiplier      float64
	MaxInterval     time.Duration
	InitialInterval time.Duration
}

type DeduplicationConfig struct {
	Enabled     bool
	Timeout     time.Duration
	CacheTTL    time.Duration
	NumCounters int64
	MaxCost     int64
	BufferItems int64
}

type SubscriberFactory func(eventName string) (message.Subscriber, error)

func NewWatermillHandlers(
	router *message.Router,
	log wm.LoggerAdapter,
	topic string,
	subscriberFactory SubscriberFactory,
	marshaler cqrs.CommandEventMarshaler,
	middlewares ...message.HandlerMiddleware,
) (*cqrs.EventProcessor, error) {

	router.AddMiddleware(middlewares...)

	eventProcessor, err := cqrs.NewEventProcessorWithConfig(
		router,
		cqrs.EventProcessorConfig{
			GenerateSubscribeTopic: func(_ cqrs.EventProcessorGenerateSubscribeTopicParams) (string, error) {
				return topic, nil
			},
			SubscriberConstructor: func(params cqrs.EventProcessorSubscriberConstructorParams) (message.Subscriber, error) {
				return subscriberFactory(params.EventName)
			},
			Marshaler: marshaler,
			Logger:    log,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create event processor: %w", err)
	}

	return eventProcessor, nil
}

func NewKafkaPublisher(logger wm.LoggerAdapter, brokers ...string) (*kafka.Publisher, error) {
	publisher, err := kafka.NewPublisher(
		kafka.PublisherConfig{
			Brokers:               brokers,
			Marshaler:             KafkaMarshaler,
			OverwriteSaramaConfig: NewSaramaConfig(),
		},
		logger,
	)
	if err != nil {
		return nil, fmt.Errorf("create kafka publisher: %w", err)
	}
	return publisher, nil

}

func NewKafkaSubscriberFactory(logger wm.LoggerAdapter, brokers ...string) SubscriberFactory {
	return func(eventName string) (message.Subscriber, error) {
		return kafka.NewSubscriber(
			kafka.SubscriberConfig{
				OverwriteSaramaConfig: NewSaramaConfig(),
				Brokers:               brokers,
				Unmarshaler:           KafkaMarshaler,
				ConsumerGroup:         eventName,
			},
			logger,
		)
	}
}

func NewRetryMiddleware(log wm.LoggerAdapter, cfg RetryConfig) message.HandlerMiddleware {
	return middleware.Retry{
		MaxRetries:      cfg.MaxRetries,
		InitialInterval: cfg.InitialInterval,
		Multiplier:      cfg.Multiplier,
		MaxInterval:     cfg.MaxInterval,
		Logger:          log,
		ShouldRetry: func(params middleware.RetryParams) bool {
			var nonRetry *NonRetryableError
			return !errors.As(params.Err, &nonRetry)
		},
	}.Middleware
}

func NewDLQMiddleware(log wm.LoggerAdapter, dlqTopic string, brokers ...string) (message.HandlerMiddleware, error) {
	dlqPublisher, err := kafka.NewPublisher(
		kafka.PublisherConfig{
			Brokers:               brokers,
			Marshaler:             kafka.DefaultMarshaler{},
			OverwriteSaramaConfig: NewSaramaConfig(),
		},
		log,
	)
	if err != nil {
		return nil, fmt.Errorf("create dlq publisher: %w", err)
	}

	poisonQueue, err := middleware.PoisonQueue(dlqPublisher, dlqTopic)
	if err != nil {
		_ = dlqPublisher.Close()
		return nil, fmt.Errorf("create poison queue: %w", err)
	}
	return poisonQueue, nil

}

type Repository struct {
	cache *cache.Cache[bool]
	ttl   time.Duration
}

func NewRepository(numCounters int64, maxCost int64, bufferItems int64, ttl time.Duration) (*Repository, error) {
	ristrettoCache, err := ristretto.NewCache(&ristretto.Config[string, bool]{
		NumCounters: numCounters,
		MaxCost:     maxCost,
		BufferItems: bufferItems,
	})
	if err != nil {
		return nil, fmt.Errorf("create ristretto cache: %w", err)
	}
	ristrettoStore := ristretto_store.NewRistretto(ristrettoCache)
	c := cache.New[bool](ristrettoStore)
	return &Repository{
		cache: c,
		ttl:   ttl,
	}, nil
}

func (r *Repository) IsDuplicate(ctx context.Context, key string) (bool, error) {
	_, err := r.cache.Get(ctx, key)
	if err == nil {
		return true, nil
	}

	if setErr := r.cache.Set(ctx, key, true, store.WithExpiration(r.ttl)); setErr != nil {
		return false, fmt.Errorf("dedup set: %w", setErr)
	}
	return false, nil
}

func NewDeduplicationMiddleware(cfg DeduplicationConfig) (message.HandlerMiddleware, error) {
	if !cfg.Enabled {
		return func(h message.HandlerFunc) message.HandlerFunc { return h }, nil
	}
	rep, err := NewRepository(cfg.NumCounters, cfg.MaxCost, cfg.BufferItems, cfg.CacheTTL)
	if err != nil {
		return nil, fmt.Errorf("create deduplication repository: %w", err)
	}
	dedup := middleware.Deduplicator{
		KeyFactory: func(m *message.Message) (string, error) { return m.UUID, nil },
		Repository: rep,
		Timeout:    cfg.Timeout,
	}
	return dedup.Middleware, nil
}
