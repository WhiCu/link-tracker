package metrics

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

type BotMetrics struct {
	CommandRequests   metric.Int64Counter   // command_requests_total
	CommandDuration   metric.Int64Histogram // command_duration_ms_total
	SentNotifications metric.Int64Counter   // sent_notification_total
}

func NewBotMetrics() (*BotMetrics, error) {
	meter := otel.Meter("bot")

	cmdReq, err := meter.Int64Counter(
		"command_requests_total",
		metric.WithDescription("Count of processed bot commands"),
	)
	if err != nil {
		return nil, err
	}

	durationBuckets := []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}
	cmdDur, err := meter.Int64Histogram(
		"command_duration_ms_total",
		metric.WithDescription("Command processing duration in milliseconds"),
		metric.WithUnit("ms"),
		metric.WithExplicitBucketBoundaries(durationBuckets...),
	)
	if err != nil {
		return nil, err
	}

	sentNotif, err := meter.Int64Counter(
		"sent_notification_total",
		metric.WithDescription("Count of sent notifications"),
	)
	if err != nil {
		return nil, err
	}

	return &BotMetrics{
		CommandRequests:   cmdReq,
		CommandDuration:   cmdDur,
		SentNotifications: sentNotif,
	}, nil
}
