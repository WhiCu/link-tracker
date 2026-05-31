package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/metrics"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	kafkadomain "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/domain"
	franzgo "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/franz-go"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type Client struct {
	log       *slog.Logger
	publisher *franzgo.Publisher
	topic     string
	metrics   *metrics.ScrapperMetrics
}

var _ service.Client = (*Client)(nil)

func New(ctx context.Context, cfg config.KafkaConfig, log *slog.Logger, metrics *metrics.ScrapperMetrics) (*Client, error) {
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("create kafka client: empty brokers list")
	}

	codec, err := franzgo.NewSerdeCodec(ctx, cfg.SchemaRegistryURL, franzgo.SchemaRawLinkUpdateEvent)
	if err != nil {
		return nil, fmt.Errorf("create serde codec: %w", err)
	}

	cl, err := franzgo.NewClient(cfg.Brokers)
	if err != nil {
		return nil, fmt.Errorf("create franz-go client: %w", err)
	}

	publisher := franzgo.NewPublisher(cl, codec)

	return &Client{
		log:       log,
		publisher: publisher,
		topic:     cfg.Topic,
		metrics:   metrics,
	}, nil
}

// SendUpdate implements [service.Client].
func (c *Client) SendUpdate(ctx context.Context, update domain.RawLinkUpdate) error {
	start := time.Now()
	c.log.DebugContext(ctx, "publishing update to kafka",
		slog.Int64("linkID", update.ID),
		slog.String("url", update.URL.String()),
		slog.Int("chats", len(update.TgChatIDs)),
	)

	event := &kafkadomain.RawLinkUpdateEvent{
		ID:          update.ID,
		URL:         update.URL.String(),
		Author:      update.Author,
		Description: update.Description,
		TgChatIds:   update.TgChatIDs,
	}

	key := fmt.Appendf(nil, "%d", update.ID)
	if err := c.publisher.Publish(ctx, c.topic, key, event); err != nil {
		return fmt.Errorf("publish link update event: %w", err)
	}
	if c.metrics != nil {
		scopeType := c.topic
		if scopeType == "" {
			scopeType = "kafka"
		}
		c.metrics.RequestDuration.Record(
			ctx,
			time.Since(start).Milliseconds(),
			metric.WithAttributes(
				attribute.String("scope", "message_broker"),
				attribute.String("scope_type", scopeType),
			),
		)
	}

	c.log.InfoContext(ctx, "update published to kafka",
		slog.Int64("linkID", update.ID),
	)
	return nil
}

func (c *Client) Close() error {
	if closeErr := c.publisher.Close(); closeErr != nil {
		return fmt.Errorf("close publisher: %w", closeErr)
	}
	return nil
}
