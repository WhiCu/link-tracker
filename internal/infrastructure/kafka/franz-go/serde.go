package franzgo

import (
	"context"
	"errors"
	"fmt"

	"github.com/hamba/avro/v2"
	"github.com/twmb/franz-go/pkg/sr"
)

type SerdeCodec struct {
	serde *sr.Serde
}

func NewSerdeCodec(
	ctx context.Context,
	schemaRegistryURL string,
	registrations ...SchemaRegistration,
) (*SerdeCodec, error) {
	if schemaRegistryURL == "" {
		return nil, errors.New("create serde codec: empty schema registry URL")
	}

	rcl, err := sr.NewClient(sr.URLs(schemaRegistryURL))
	if err != nil {
		return nil, fmt.Errorf("create schema registry client: %w", err)
	}

	var serde sr.Serde

	for _, reg := range registrations {
		info, regErr := rcl.CreateSchema(ctx, reg.Subject, sr.Schema{
			Schema: reg.Schema.String(),
			Type:   sr.TypeAvro,
		})
		if regErr != nil {
			return nil, fmt.Errorf("register schema %q: %w", reg.Subject, regErr)
		}

		schema := reg.Schema
		serde.Register(
			info.ID,
			reg.Type,
			sr.EncodeFn(func(v any) ([]byte, error) {
				return avro.Marshal(schema, v)
			}),
			sr.DecodeFn(func(b []byte, v any) error {
				return avro.Unmarshal(schema, b, v)
			}),
		)
	}

	return &SerdeCodec{serde: &serde}, nil
}

func (c *SerdeCodec) Encode(v any) ([]byte, error) {
	b, err := c.serde.Encode(v)
	if err != nil {
		return nil, fmt.Errorf("serde encode: %w", err)
	}
	return b, nil
}

func (c *SerdeCodec) Decode(data []byte, v any) error {
	if err := c.serde.Decode(data, v); err != nil {
		return fmt.Errorf("serde decode: %w", err)
	}
	return nil
}
