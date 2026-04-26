package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	watermillkafka "github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/watermill"
)

type Client struct {
	log       *slog.Logger
	eventBus  *cqrs.EventBus
	publisher *watermillkafka.Publisher
}

var _ service.Client = (*Client)(nil)

func New(ctx context.Context, cfg config.KafkaConfig, log *slog.Logger) (*Client, error) {
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("create kafka client: empty brokers list")
	}

	logger := watermill.NewWatermillLogger(log)

	publisher, err := watermill.NewKafkaPublisher(logger, cfg.Brokers...)
	if err != nil {
		return nil, fmt.Errorf("create kafka publisher: %w", err)
	}

	avroMarshaler, err := watermill.NewAvroMarshaler(ctx, cfg.SchemaRegistryURL)
	if err != nil {
		return nil, fmt.Errorf("create avro marshaler: %w", err)
	}

	eventBus, err := watermill.NewEventBus(
		cfg.Topic,
		publisher,
		avroMarshaler,
	)
	if err != nil {
		return nil, fmt.Errorf("create event bus: %w", err)
	}

	return &Client{
		log:       log,
		eventBus:  eventBus,
		publisher: publisher,
	}, nil
}

// SendUpdate implements [service.Client].
func (c *Client) SendUpdate(ctx context.Context, update domain.LinkUpdate) error {
	c.log.DebugContext(ctx, "publishing update to kafka",
		slog.Int64("linkID", update.ID),
		slog.String("url", update.URL.String()),
		slog.Int("chats", len(update.TgChatIDs)),
	)

	event := &watermill.LinkUpdateEvent{
		ID:          update.ID,
		URL:         update.URL.String(),
		Description: update.Description,
		TgChatIds:   update.TgChatIDs,
	}
	if err := c.eventBus.Publish(ctx, event); err != nil {
		return fmt.Errorf("publish link update event: %w", err)
	}

	c.log.InfoContext(ctx, "update published to kafka",
		slog.Int64("linkID", update.ID),
	)

	return nil
}

func (c *Client) Close() error {
	if c.publisher == nil {
		return nil
	}
	if err := c.publisher.Close(); err != nil {
		return fmt.Errorf("close kafka publisher: %w", err)
	}

	return nil
}
