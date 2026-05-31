package service

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/metrics"
	pkgclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type metricsLinkChecker struct {
	next    linkChecker
	metrics *metrics.ScrapperMetrics
}

type linkChecker interface {
	CheckForUpdates(ctx context.Context, link url.URL, since time.Time) (*pkgclient.CheckResult, error)
}

func newMetricsLinkChecker(next linkChecker, metrics *metrics.ScrapperMetrics) *metricsLinkChecker {
	return &metricsLinkChecker{next: next, metrics: metrics}
}

func (m *metricsLinkChecker) CheckForUpdates(ctx context.Context, link url.URL, since time.Time) (*pkgclient.CheckResult, error) {
	start := time.Now()

	res, err := m.next.CheckForUpdates(ctx, link, since)

	if m.metrics == nil {
		return res, fmt.Errorf("metrics not initialized: %w", err)
	}

	host := normalizeHost(link)
	m.metrics.RequestDuration.Record(
		ctx,
		time.Since(start).Milliseconds(),
		metric.WithAttributes(
			attribute.String("scope", "external_source"),
			attribute.String("scope_type", host),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to check for updates: %w", err)
	}
	return res, nil
}

func normalizeHost(link url.URL) string {
	host := link.Hostname()
	if host == "" {
		return "unknown"
	}
	return host
}
