package tg

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/metrics"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type metricsClient struct {
	next    Service
	metrics *metrics.BotMetrics
}

func NewMetricsClient(base Service, m *metrics.BotMetrics) Service {
	return &metricsClient{next: base, metrics: m}
}

func (c *metricsClient) RegisterChat(ctx context.Context, chatID int64) error {
	start := time.Now()
	err := c.next.RegisterChat(ctx, chatID)
	c.recordDuration(ctx, "RegisterChat", start)
	if err != nil {
		return fmt.Errorf("failed to register chat: %w", err)
	}
	return nil
}

func (c *metricsClient) DeleteChat(ctx context.Context, chatID int64) error {
	start := time.Now()
	err := c.next.DeleteChat(ctx, chatID)
	c.recordDuration(ctx, "DeleteChat", start)
	if err != nil {
		return fmt.Errorf("failed to delete chat: %w", err)
	}
	return nil
}

func (c *metricsClient) GetLinks(ctx context.Context, chatID int64, tags []string) ([]domain.Link, error) {
	start := time.Now()
	links, err := c.next.GetLinks(ctx, chatID, tags)
	c.recordDuration(ctx, "GetLinks", start)
	if err != nil {
		return links, fmt.Errorf("failed to get links: %w", err)
	}
	return links, nil
}

func (c *metricsClient) AddLink(ctx context.Context, chatID int64, link url.URL, tags []string, filters []string) (*domain.Link, error) {
	start := time.Now()
	l, err := c.next.AddLink(ctx, chatID, link, tags, filters)
	c.recordDuration(ctx, "AddLink", start)
	if err != nil {
		return l, fmt.Errorf("failed to add link: %w", err)
	}
	return l, nil
}

func (c *metricsClient) DeleteLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error) {
	start := time.Now()
	l, err := c.next.DeleteLink(ctx, chatID, link)
	c.recordDuration(ctx, "DeleteLink", start)
	if err != nil {
		return l, fmt.Errorf("failed to delete link: %w", err)
	}
	return l, nil
}

func (c *metricsClient) AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	start := time.Now()
	err := c.next.AddLinkTag(ctx, chatID, linkURL, tag)
	c.recordDuration(ctx, "AddLinkTag", start)
	if err != nil {
		return fmt.Errorf("failed to add link tag: %w", err)
	}
	return nil
}

func (c *metricsClient) RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	start := time.Now()
	err := c.next.RemoveLinkTag(ctx, chatID, linkURL, tag)
	c.recordDuration(ctx, "RemoveLinkTag", start)
	if err != nil {
		return fmt.Errorf("failed to remove link tag: %w", err)
	}
	return nil
}

func (c *metricsClient) recordDuration(ctx context.Context, scopeType string, start time.Time) {
	if c.metrics == nil {
		return
	}
	durationMs := time.Since(start).Milliseconds()
	c.metrics.CommandDuration.Record(
		ctx,
		durationMs,
		metric.WithAttributes(
			attribute.String("scope", "scrapper_sync_api"),
			attribute.String("scope_type", scopeType),
		),
	)
}
