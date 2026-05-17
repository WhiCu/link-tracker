package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/agent/server"
	"go.uber.org/fx"
)

func NewKafka(serverCtx context.Context, log *slog.Logger, lc fx.Lifecycle, server *server.Server) {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			log.Info("AI kafka consumer starting")
			go func() {
				if runErr := server.Run(serverCtx); runErr != nil && !errors.Is(runErr, context.Canceled) {
					log.Error("AI kafka consumer failed", slog.Any("error", runErr))
				}
			}()
			return nil
		},
		OnStop: func(_ context.Context) error {
			serverErr := server.Close()

			if serverErr != nil {
				return fmt.Errorf("close ai kafka resources: server=%v", serverErr)
			}

			log.Info("AI kafka consumer stopped")
			return nil
		},
	})
}
