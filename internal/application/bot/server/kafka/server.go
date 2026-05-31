package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"

	"github.com/twmb/franz-go/pkg/kgo"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/metrics"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	kafkadomain "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/domain"
	franzgo "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/franz-go"
)

type Service interface {
	SendUpdate(ctx context.Context, update domain.ProcessedLinkUpdate) error
}

type Server struct {
	log       *slog.Logger
	consumer  *franzgo.Consumer
	dlqClient *kgo.Client
}

func New(ctx context.Context, cfg config.KafkaConfig, log *slog.Logger, service Service, metrics *metrics.BotMetrics) (*Server, error) {
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("create kafka server: empty brokers list")
	}

	codec, err := franzgo.NewSerdeCodec(ctx, cfg.SchemaRegistryURL, franzgo.SchemaProcessedLinkUpdateEvent)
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

	dlqClient, err := franzgo.NewClient(cfg.Brokers)
	if err != nil {
		return nil, fmt.Errorf("create dlq client: %w", err)
	}

	handler := func(ctx context.Context, record *kgo.Record) error {
		var event kafkadomain.ProcessedLinkUpdateEvent
		if decodeErr := codec.Decode(record.Value, &event); decodeErr != nil {
			log.Error("failed to decode record", slog.String("error", decodeErr.Error()))
			return franzgo.NewNonRetryableError(decodeErr)
		}
		return handleLinkProcessedUpdate(ctx, &event, service, log, metrics)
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
	s.log.Info("kafka consumer starting")
	if err := s.consumer.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("run kafka consumer: %w", err)
	}
	return nil
}

func (s *Server) Close() error {
	if s.dlqClient != nil {
		s.dlqClient.Close()
	}
	if consumerCloseErr := s.consumer.Close(); consumerCloseErr != nil {
		return fmt.Errorf("close consumer: %w", consumerCloseErr)
	}
	return nil
}

func handleLinkProcessedUpdate(
	ctx context.Context,
	event *kafkadomain.ProcessedLinkUpdateEvent,
	service Service,
	log *slog.Logger,
	metrics *metrics.BotMetrics,
) error {
	if event.URL == "" {
		log.ErrorContext(ctx, "link update event has empty url, skipping",
			slog.Int64("link_id", event.ID),
		)
		return fmt.Errorf("new non retryable error: %w", franzgo.NewNonRetryableError(errors.New("link update event has empty url")))
	}

	parsedURL, err := url.Parse(event.URL)
	if err != nil {
		log.ErrorContext(ctx, "failed to parse update url, skipping",
			slog.Int64("link_id", event.ID),
			slog.String("url", event.URL),
			slog.String("error", err.Error()),
		)
		return fmt.Errorf("new non retryable error: %w", franzgo.NewNonRetryableError(errors.New("failed to parse update url")))
	}

	priority, err := domain.FromString(event.Priority)
	if err != nil {
		log.ErrorContext(ctx, "invalid priority value, skipping",
			slog.Int64("link_id", event.ID),
			slog.String("priority", event.Priority),
			slog.String("error", err.Error()),
		)
		return fmt.Errorf("new non retryable error: %w", franzgo.NewNonRetryableError(errors.New("invalid priority value")))
	}

	update, err := domain.NewProcessedLinkUpdate(event.ID, *parsedURL, priority, event.Description, event.TgChatIds)
	if err != nil {
		log.ErrorContext(ctx, "invalid link update event data, skipping",
			slog.Int64("link_id", event.ID),
			slog.String("url", event.URL),
			slog.String("error", err.Error()),
		)
		return fmt.Errorf("new non retryable error: %w", franzgo.NewNonRetryableError(err))
	}

	if err = service.SendUpdate(ctx, update); err != nil {
		return fmt.Errorf("send update: %w", err)
	}

	if metrics != nil {
		metrics.SentNotifications.Add(ctx, 1)
	}

	log.InfoContext(ctx, "link update processed",
		slog.Int64("linkID", event.ID),
		slog.Int("chats", len(event.TgChatIds)),
	)
	return nil
}
