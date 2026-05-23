package franzgo

import (
	"context"
	"log/slog"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Handler func(ctx context.Context, record *kgo.Record) error

// Middleware — обёртка над Handler.
type Middleware func(Handler) Handler

type Consumer struct {
	client  *kgo.Client
	log     *slog.Logger
	handler Handler
}

func NewConsumer(
	client *kgo.Client,
	log *slog.Logger,
	handler Handler,
	middlewares ...Middleware,
) *Consumer {
	h := handler
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}

	return &Consumer{
		client:  client,
		log:     log,
		handler: h,
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	c.log.Info("starting kafka consumer")

	for {
		fetches := c.client.PollFetches(ctx)
		c.log.Debug("polling kafka fetches")

		if ctx.Err() != nil {
			c.log.Info("stopping kafka consumer", "reason", ctx.Err())
			return nil
		}
		if fetches.IsClientClosed() {
			c.log.Info("kafka consumer client closed")
			return nil
		}

		fetches.EachError(func(topic string, partition int32, err error) {
			c.log.Error("kafka fetch error",
				slog.String("topic", topic),
				slog.Int("partition", int(partition)),
				slog.String("error", err.Error()),
			)
		})

		fetches.EachRecord(func(record *kgo.Record) {
			c.log.Debug("processing kafka record")
			if err := c.handler(ctx, record); err != nil {
				c.log.Error("failed to process record after all retries",
					slog.String("topic", record.Topic),
					slog.Int("partition", int(record.Partition)),
					slog.Int64("offset", record.Offset),
					slog.String("error", err.Error()),
				)
			}
		})

		c.log.Debug("finished processing kafka fetches")
	}
}

func (c *Consumer) Close() error {
	c.client.Close()
	return nil
}
