package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"

	"github.com/twmb/franz-go/pkg/kgo"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	kafkadomain "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/domain"
	franzgo "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/franz-go"
)

type Service interface {
	SendUpdate(ctx context.Context, rawUpdate domain.RawLinkUpdate) error
}
type Server struct {
	log       *slog.Logger
	consumer  *franzgo.Consumer
	dlqClient *kgo.Client
}

func New(ctx context.Context, cfg config.KafkaConfig, log *slog.Logger, service Service) (*Server, error) {
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("create kafka server: empty brokers list")
	}

	codec, err := franzgo.NewSerdeCodec(ctx, cfg.SchemaRegistryURL, franzgo.SchemaRawLinkUpdateEvent)
	if err != nil {
		return nil, fmt.Errorf("create serde codec: %w", err)
	}

	consumerClient, err := franzgo.NewClient(cfg.Brokers,
		kgo.ConsumerGroup(cfg.ConsumerGroup),
		kgo.ConsumeTopics(cfg.Topic),
	)
	if err != nil {
		return nil, fmt.Errorf("create consumer client: %w", err)
	}

	dlqClient, err := franzgo.NewClient(cfg.Brokers, kgo.AllowAutoTopicCreation())
	if err != nil {
		return nil, fmt.Errorf("create dlq client: %w", err)
	}

	handler := func(ctx context.Context, record *kgo.Record) error {
		log.Debug("received kafka record")
		var event kafkadomain.RawLinkUpdateEvent
		if decodeErr := codec.Decode(record.Value, &event); decodeErr != nil {
			log.Error("failed to decode record", slog.String("error", decodeErr.Error()))
			return franzgo.NewNonRetryableError(decodeErr)
		}

		parsedURL, parseErr := url.Parse(event.URL)
		if parseErr != nil || event.URL == "" {
			log.Error("invalid url in raw update, skipping",
				slog.Int64("link_id", event.ID),
				slog.String("url", event.URL),
			)
			return franzgo.NewNonRetryableError(errors.New("invalid url"))
		}

		rawUpdate, domainErr := domain.NewRawLinkUpdate(
			event.ID,
			*parsedURL,
			event.Author,
			event.Description,
			event.TgChatIds,
		)
		if domainErr != nil {
			log.Error("failed to create RawLinkUpdate from event", slog.String("error", domainErr.Error()))
			return franzgo.NewNonRetryableError(domainErr)
		}

		log.DebugContext(ctx, "received raw update from kafka",
			slog.Int64("link_id", rawUpdate.ID),
			slog.String("url", rawUpdate.URL.String()),
		)
		return service.SendUpdate(ctx, rawUpdate)
	}

	dedup, err := franzgo.Deduplication(franzgo.DeduplicationConfig{
		Enabled:     cfg.Deduplication.Enabled,
		Timeout:     cfg.Deduplication.Timeout,
		CacheTTL:    cfg.Deduplication.CacheTTL,
		NumCounters: cfg.Deduplication.NumCounters,
		MaxCost:     cfg.Deduplication.MaxCost,
		BufferItems: cfg.Deduplication.BufferItems,
	})
	if err != nil {
		return nil, fmt.Errorf("create dedup middleware: %w", err)
	}

	retry := franzgo.Retry(franzgo.RetryConfig{
		MaxRetries:      cfg.Relay.MaxRetries,
		Multiplier:      cfg.Relay.Multiplier,
		MaxInterval:     cfg.Relay.MaxInterval,
		InitialInterval: cfg.Relay.InitialInterval,
	})

	consumer := franzgo.NewConsumer(consumerClient, log, handler,
		franzgo.Recoverer(log),
		dedup,
		franzgo.DLQ(dlqClient, cfg.DLQTopic),
		retry,
	)

	return &Server{
		log:       log,
		consumer:  consumer,
		dlqClient: dlqClient,
	}, nil
}

func (s *Server) Run(ctx context.Context) error {
	s.log.Info("AI Agent kafka consumer starting")
	if err := s.consumer.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("run kafka consumer: %w", err)
	}
	return nil
}

func (s *Server) Close() error {
	if s.consumer != nil {
		_ = s.consumer.Close()
	}
	if s.dlqClient != nil {
		s.dlqClient.Close()
	}
	return nil
}
