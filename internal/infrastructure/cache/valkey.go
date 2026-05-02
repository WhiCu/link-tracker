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

func (c *ValkeyLinksCache) key(chatID int64) string {
	return fmt.Sprintf("%s:%d", c.keyPrefix, chatID)
}

func (c *ValkeyLinksCache) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	cmd := c.client.B().Get().Key(c.key(chatID)).Build()

	resp := c.client.Do(ctx, cmd)
	if err := resp.Error(); err != nil {
		if valkey.IsValkeyNil(err) {
			return nil, ErrCacheMiss
		}

		return nil, fmt.Errorf("valkey get: %w", err)
	}

	var links []domain.Link
	if err := resp.DecodeJSON(&links); err != nil {
		return nil, fmt.Errorf("decode cached links: %w", err)
	}

	return links, nil
}

func (c *ValkeyLinksCache) SetLinks(ctx context.Context, chatID int64, links []domain.Link) error {
	if c == nil || c.client == nil {
		return nil
	}

	payload, err := json.Marshal(links)
	if err != nil {
		return fmt.Errorf("encode links for cache: %w", err)
	}

	cmd := c.client.B().Set().Key(c.key(chatID)).Value(string(payload)).Ex(c.ttl).Build()
	if err := c.client.Do(ctx, cmd).Error(); err != nil {
		return fmt.Errorf("valkey set: %w", err)
	}

	return nil
}

func (c *ValkeyLinksCache) InvalidateLinks(ctx context.Context, chatID int64) error {
	if c == nil || c.client == nil {
		return nil
	}

	cmd := c.client.B().Del().Key(c.key(chatID)).Build()

	if err := c.client.Do(ctx, cmd).Error(); err != nil {
		return fmt.Errorf("valkey del: %w", err)
	}

	return nil
}
