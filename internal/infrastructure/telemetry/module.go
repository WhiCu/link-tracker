package telemetry

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.uber.org/fx"
)

func New(ctx context.Context, cfg config.TelemetryConfig, log *slog.Logger, lc fx.Lifecycle) error {
	stop, err := InitTelemetry(ctx, cfg, log)
	if err != nil {
		return err
	}

	lc.Append(fx.Hook{
		OnStop: func(stopCtx context.Context) error {
			stop(stopCtx)
			return nil
		},
	})

	return nil
}
