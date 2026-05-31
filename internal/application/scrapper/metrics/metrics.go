package metrics

import (
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

type ScrapperMetrics struct {
	LinksOnTrack    metric.Int64UpDownCounter // links_on_track_total
	RequestDuration metric.Int64Histogram     // request_duration_ms_total
	APIRequests     metric.Int64Counter       // api_requests_total
}

func NewScrapperMetrics() (*ScrapperMetrics, error) {
	meter := otel.Meter("scrapper")

	links, err := meter.Int64UpDownCounter(
		"links_on_track_total",
		metric.WithDescription("Number of tracked links in storage"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create links_on_track_total counter: %w", err)
	}

	durationBuckets := []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}
	reqDur, err := meter.Int64Histogram(
		"request_duration_ms_total",
		metric.WithDescription("Operation duration in milliseconds"),
		metric.WithUnit("ms"),
		metric.WithExplicitBucketBoundaries(durationBuckets...),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request_duration_ms_total histogram: %w", err)
	}

	apiReq, err := meter.Int64Counter(
		"api_requests_total",
		metric.WithDescription("Count of incoming API requests"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create api_requests_total counter: %w", err)
	}

	return &ScrapperMetrics{
		LinksOnTrack:    links,
		RequestDuration: reqDur,
		APIRequests:     apiReq,
	}, nil
}
