package scrapper

import (
	"context"
	"log/slog"
	"net"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.uber.org/fx"
)

func New(cfg config.ServerConfig, log *slog.Logger, lc fx.Lifecycle, server *http.Server) error {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			lst, err := net.Listen("tcp", cfg.Host+":"+cfg.Port)
			if err != nil {
				return err
			}
			log.Info("server starting", slog.String("host", cfg.Host), slog.String("port", cfg.Port))
			go func() {
				if err := server.Serve(lst); err != nil && err != http.ErrServerClosed {
					log.Error("server error", slog.Any("error", err))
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
