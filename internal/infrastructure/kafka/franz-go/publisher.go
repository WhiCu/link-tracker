package franzgo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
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
	data, encodeErr := p.codec.Encode(event)
	if encodeErr != nil {
		return fmt.Errorf("encode event: %w", encodeErr)
	}

	rec := &kgo.Record{
		Topic: topic,
		Key:   key,
		Value: data,
		Headers: []kgo.RecordHeader{
			{
				Key:   "uuid",
				Value: []byte(uuid.New().String()),
			},
		},
	}

	if produceErr := p.client.ProduceSync(ctx, rec).FirstErr(); produceErr != nil {
		return fmt.Errorf("produce to kafka: %w", produceErr)
	}

	return nil
}

func (p *Publisher) Close() error {
	p.client.Close()
	return nil
}
