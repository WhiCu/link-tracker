package scrapper

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.uber.org/fx"
)

func New(serverCtx context.Context, cfg config.ServerConfig, log *slog.Logger, lc fx.Lifecycle, server *http.Server) error {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			var lc net.ListenConfig
			lst, err := lc.Listen(serverCtx, "tcp", cfg.Host+":"+cfg.Port)
			if err != nil {
				return fmt.Errorf("listen scrapper server: %w", err)
			}
			log.Info("server starting", slog.String("host", cfg.Host), slog.String("port", cfg.Port))
			go func() {
				if serveErr := server.Serve(lst); serveErr != nil && serveErr != http.ErrServerClosed {
					log.Error("server error", slog.Any("error", serveErr))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("server stopping")
			return server.Shutdown(ctx)
		},
	})
	return nil
}
