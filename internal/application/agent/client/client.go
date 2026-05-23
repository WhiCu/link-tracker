package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/agent/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	kafkadomain "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/domain"
	franzgo "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/franz-go"
)

type Config struct {
	Brokers           []string
	SchemaRegistryURL string
	Topic             string
}

type Client struct {
	log       *slog.Logger
	publisher *franzgo.Publisher
	topic     string
}

var _ service.Client = (*Client)(nil)

func New(ctx context.Context, cfg Config, log *slog.Logger) (*Client, error) {
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("create kafka client: empty brokers list")
	}

	codec, err := franzgo.NewSerdeCodec(ctx, cfg.SchemaRegistryURL, franzgo.SchemaProcessedLinkUpdateEvent)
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
	}, nil
}

func (c *Client) SendUpdate(ctx context.Context, update domain.ProcessedLinkUpdate) error {
	c.log.DebugContext(ctx, "publishing processed update to kafka",
		slog.Int64("linkID", update.ID),
		slog.String("priority", update.Priority.Level),
	)

	event := &kafkadomain.ProcessedLinkUpdateEvent{
		ID:          update.ID,
		URL:         update.URL.String(),
		Priority:    update.Priority.Level,
		Description: update.Description,
		TgChatIds:   update.TgChatIDs,
	}

	key := []byte(strconv.FormatInt(update.ID, 10))
	if err := c.publisher.Publish(ctx, c.topic, key, event); err != nil {
		return fmt.Errorf("publish processed update event: %w", err)
	}

	c.log.InfoContext(ctx, "processed update published to kafka", slog.Int64("linkID", update.ID))
	return nil
}

func (c *Client) Close() error {
	if closeErr := c.publisher.Close(); closeErr != nil {
		return fmt.Errorf("close publisher: %w", closeErr)
	}
	return nil
}
