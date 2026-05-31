package telemetry

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

const (
	otelRuntimeInterval = 10 * time.Second
)

func InitTelemetry(ctx context.Context, cfg config.TelemetryConfig, log *slog.Logger) (func(context.Context), error) {
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(cfg.ServiceVersion),
			attribute.String("deployment.environment", cfg.Environment),
		),
		resource.WithHost(),
		resource.WithProcess(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	tp, err := newTracerProvider(ctx, cfg, res)
	if err != nil {
		log.Error("Failed to create tracer provider", slog.Any("error", err))
		return nil, err
	}

	mp, err := newMeterProvider(ctx, cfg, res)
	if err != nil {
		log.Error("Failed to create meter provider", slog.Any("error", err))
		_ = tp.Shutdown(ctx)
		return nil, err
	}

	if errRuntime := runtime.Start(runtime.WithMinimumReadMemStatsInterval(otelRuntimeInterval)); errRuntime != nil {
		log.Error("Failed to start runtime metrics", slog.Any("error", errRuntime))
		_ = tp.Shutdown(ctx)
		_ = mp.Shutdown(ctx)
		return nil, fmt.Errorf("failed to start runtime metrics: %w", errRuntime)
	}

	shutdownFunc := func(shutdownCtx context.Context) {
		if errTrace := tp.Shutdown(shutdownCtx); errTrace != nil {
			log.Error("Failed to shutdown tracer provider", slog.Any("error", errTrace))
			otel.Handle(fmt.Errorf("failed to shutdown tracer provider: %w", errTrace))
		}
		if errMeter := mp.Shutdown(shutdownCtx); errMeter != nil {
			log.Error("Failed to shutdown meter provider", slog.Any("error", errMeter))
			otel.Handle(fmt.Errorf("failed to shutdown meter provider: %w", errMeter))
		}
	}

	return shutdownFunc, nil
}

func newTracerProvider(ctx context.Context, cfg config.TelemetryConfig, res *resource.Resource) (*sdktrace.TracerProvider, error) {
	exporterOpts := []otlptracegrpc.Option{
		otlptracegrpc.WithEndpoint(cfg.Exporter.Endpoint),
		otlptracegrpc.WithTimeout(cfg.Exporter.Timeout),
	}

	if cfg.Exporter.Insecure {
		exporterOpts = append(exporterOpts, otlptracegrpc.WithInsecure())
	}

	if cfg.Exporter.Compressor != "" {
		exporterOpts = append(exporterOpts, otlptracegrpc.WithCompressor(cfg.Exporter.Compressor))
	}

	exporter, err := otlptracegrpc.New(ctx, exporterOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP gRPC trace exporter: %w", err)
	}

	var baseSampler sdktrace.Sampler
	switch cfg.Sampler.Type {
	case "always":
		baseSampler = sdktrace.AlwaysSample()
	case "never":
		baseSampler = sdktrace.NeverSample()
	case "ratio":
		baseSampler = sdktrace.TraceIDRatioBased(cfg.Sampler.Ratio)
	default:
		baseSampler = sdktrace.AlwaysSample()
	}

	finalSampler := baseSampler
	if cfg.Sampler.ParentBased {
		finalSampler = sdktrace.ParentBased(baseSampler)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(finalSampler),
	)

	otel.SetTracerProvider(tp)
	return tp, nil
}

func newMeterProvider(ctx context.Context, cfg config.TelemetryConfig, res *resource.Resource) (*sdkmetric.MeterProvider, error) {
	exporterOpts := []otlpmetricgrpc.Option{
		otlpmetricgrpc.WithEndpoint(cfg.Exporter.Endpoint),
		otlpmetricgrpc.WithTimeout(cfg.Exporter.Timeout),
	}

	if cfg.Exporter.Insecure {
		exporterOpts = append(exporterOpts, otlpmetricgrpc.WithInsecure())
	}

	if cfg.Exporter.Compressor != "" {
		exporterOpts = append(exporterOpts, otlpmetricgrpc.WithCompressor(cfg.Exporter.Compressor))
	}

	exporter, err := otlpmetricgrpc.New(ctx, exporterOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP gRPC metric exporter: %w", err)
	}

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(
			sdkmetric.NewPeriodicReader(
				exporter,
				sdkmetric.WithInterval(cfg.Metric.Interval),
			),
		),
	)

	otel.SetMeterProvider(mp)
	return mp, nil
}
