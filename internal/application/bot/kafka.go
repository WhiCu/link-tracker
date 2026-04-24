package bot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	kafkaserver "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/kafka"
	"go.uber.org/fx"
)

func NewKafka(serverCtx context.Context, log *slog.Logger, lc fx.Lifecycle, server *kafkaserver.Server) {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			log.Info("kafka consumer starting")
			go func() {
				if runErr := server.Run(serverCtx); runErr != nil && !errors.Is(runErr, context.Canceled) {
					log.Error("kafka consumer failed", slog.Any("error", runErr))
				}
			}()
			return nil
		},
		OnStop: func(_ context.Context) error {
			if err := server.Close(); err != nil {
				return fmt.Errorf("close kafka consumer: %w", err)
			}

			log.Info("kafka consumer stopped")
			return nil
		},
	})
}
