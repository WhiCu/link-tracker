package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/valkey-io/valkey-go"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type ValkeyLinksCache struct {
	client    valkey.Client
	keyPrefix string
	ttl       time.Duration
}

func NewValkeyLinksCache(keyPrefix string, ttl time.Duration, addresses ...string) (*ValkeyLinksCache, error) {
	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress: addresses,
	})
	if err != nil {
		return nil, fmt.Errorf("create valkey client: %w", err)
	}

	return &ValkeyLinksCache{
		client:    client,
		keyPrefix: keyPrefix,
		ttl:       ttl,
	}, nil
}

func (c *ValkeyLinksCache) Close() {
	if c == nil || c.client == nil {
		return
	}

	c.client.Close()
}

func (c *ValkeyLinksCache) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	cmd := c.client.B().Get().Key(c.key(chatID)).Build()

	resp := c.client.Do(ctx, cmd)
	if respErr := resp.Error(); respErr != nil {
		if valkey.IsValkeyNil(respErr) {
			return nil, ErrCacheMiss
		}

		return nil, fmt.Errorf("valkey get: %w", respErr)
	}

	var links []domain.Link
	if decodeErr := resp.DecodeJSON(&links); decodeErr != nil {
		return nil, fmt.Errorf("decode cached links: %w", decodeErr)
	}

	return links, nil
}

func (c *ValkeyLinksCache) SetLinks(ctx context.Context, chatID int64, links []domain.Link) error {
	if c == nil || c.client == nil {
		return nil
	}

	payload, marshalErr := json.Marshal(links)
	if marshalErr != nil {
		return fmt.Errorf("encode links for cache: %w", marshalErr)
	}

	cmd := c.client.B().Set().Key(c.key(chatID)).Value(string(payload)).Ex(c.ttl).Build()
	if setErr := c.client.Do(ctx, cmd).Error(); setErr != nil {
		return fmt.Errorf("valkey set: %w", setErr)
	}

	return nil
}

func (c *ValkeyLinksCache) InvalidateLinks(ctx context.Context, chatID int64) error {
	if c == nil || c.client == nil {
		return nil
	}

	cmd := c.client.B().Del().Key(c.key(chatID)).Build()

	if delErr := c.client.Do(ctx, cmd).Error(); delErr != nil {
		return fmt.Errorf("valkey del: %w", delErr)
	}

	return nil
}

func (c *ValkeyLinksCache) key(chatID int64) string {
	return fmt.Sprintf("%s:%d", c.keyPrefix, chatID)
}
