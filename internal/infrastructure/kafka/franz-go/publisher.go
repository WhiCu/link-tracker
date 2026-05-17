package franzgo

import (
	"context"
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Publisher struct {
	client *kgo.Client
	codec  *SerdeCodec
}

func NewPublisher(client *kgo.Client, codec *SerdeCodec) *Publisher {
	return &Publisher{client: client, codec: codec}
}

func (p *Publisher) Publish(ctx context.Context, topic string, key []byte, event any) error {
	data, err := p.codec.Encode(event)
	if err != nil {
		return fmt.Errorf("encode event: %w", err)
	}

	rec := &kgo.Record{
		Topic: topic,
		Key:   key,
		Value: data,
	}

	if err := p.client.ProduceSync(ctx, rec).FirstErr(); err != nil {
		return fmt.Errorf("produce to kafka: %w", err)
	}

	return nil
}

func (p *Publisher) Close() error {
	p.client.Close()
	return nil
}
