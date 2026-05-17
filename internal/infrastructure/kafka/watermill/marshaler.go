package watermill

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/hamba/avro/v2"
	"github.com/hamba/avro/v2/registry"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/domain"
)

type AvroMarshaler struct {
	client *registry.Client

	schemaID int
}

const headerSize int = 5

const linkUpdateEventName = "gitlab.education.tbank.ru.linktracker.LinkUpdateEvent"

func NewAvroMarshaler(ctx context.Context, registryURL string) (*AvroMarshaler, error) {
	client, err := registry.NewClient(registryURL)
	if err != nil {
		return nil, fmt.Errorf("create registry client: %w", err)
	}

	am := &AvroMarshaler{client: client}

	if err = am.registerSchema(ctx); err != nil {
		return nil, err
	}
	return am, nil
}

func (m *AvroMarshaler) Marshal(v any) (*message.Message, error) {
	e, err := toEvent(v)
	if err != nil {
		return nil, NewNonRetryableError(err)
	}

	b, err := e.Marshal()
	if err != nil {
		return nil, NewNonRetryableError(fmt.Errorf("avro encode: %w", err))
	}

	encoded := make([]byte, headerSize+len(b))
	encoded[0] = 0
	binary.BigEndian.PutUint32(encoded[1:5], uint32(m.schemaID))
	copy(encoded[5:], b)

	msg := message.NewMessage(
		watermill.NewUUID(),
		encoded,
	)
	msg.Metadata.Set("name", m.Name(v))

	return msg, nil
}

func (m *AvroMarshaler) Unmarshal(msg *message.Message, v any) error {
	if len(msg.Payload) < 5 || msg.Payload[0] != 0 {
		return NewNonRetryableError(errors.New("invalid message format: missing magic byte"))
	}

	schemaID := int(binary.BigEndian.Uint32(msg.Payload[1:5]))

	schema, err := m.client.GetSchema(msg.Context(), schemaID)
	if err != nil {
		return fmt.Errorf("registry get schema error: %w", err)
	}

	if unmarshalerr := avro.Unmarshal(schema, msg.Payload[5:], v); unmarshalerr != nil {
		return NewNonRetryableError(fmt.Errorf("avro unmarshal error: %w", unmarshalerr))
	}

	return nil
}

func (m *AvroMarshaler) Name(v any) string {
	switch v.(type) {
	case *domain.LinkUpdateEvent, domain.LinkUpdateEvent:
		return linkUpdateEventName
	}

	return fmt.Sprintf("%T", v)
}

func (m *AvroMarshaler) NameFromMessage(msg *message.Message) string {
	return msg.Metadata.Get("name")
}

func (m *AvroMarshaler) registerSchema(ctx context.Context) error {
	schemaID, _, err := m.client.CreateSchema(ctx, linkUpdateEventName, (&domain.LinkUpdateEvent{}).Schema().String())
	if err != nil {
		return fmt.Errorf("register schema: %w", err)
	}
	m.schemaID = schemaID
	return nil
}

func toEvent(v any) (*domain.LinkUpdateEvent, error) {
	switch e := v.(type) {
	case *domain.LinkUpdateEvent:
		return e, nil
	case domain.LinkUpdateEvent:
		return &e, nil
	default:
		return nil, fmt.Errorf("unsupported type %T, expected *LinkUpdateEvent", v)
	}
}
