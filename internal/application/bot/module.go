package bot

import (
	"log/slog"

	client "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/client/http"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/telegram"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"bot",
	fx.Decorate(func(log *slog.Logger) *slog.Logger {
		return log.With(slog.String("module", "bot")).WithGroup("bot")
	}),

	fx.Module("client",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("client")
		}),
		fx.Provide(
			fx.Annotate(
				client.New,
				fx.As(new(service.Client)),
			),
		),
	),

	fx.Module("service",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("service")
		}),
		fx.Provide(service.New),
	),

	fx.Provide(service.NewBot),
	fx.Invoke(func(_ *telegram.Bot) {}),
)

var HTTPModule = fx.Module(
	"bot-http",
	fx.Decorate(func(log *slog.Logger) *slog.Logger {
		return log.With(slog.String("module", "bot")).WithGroup("bot")
	}),

	fx.Provide(func(cfg *config.Config) config.ServerConfig {
		return cfg.Server
	}),

	fx.Module("client",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("client")
		}),
		fx.Provide(
			fx.Annotate(
				client.New,
				fx.As(new(service.Client)),
			),
		),
	),

	fx.Module("service",
		fx.Decorate(func(log *slog.Logger) *slog.Logger {
			return log.WithGroup("service")
		}),
		fx.Provide(
			fx.Annotate(
				service.New,
				fx.As(new(server.Service)),
			),
		),
	),

	fx.Provide(server.New),
	fx.Invoke(NewHTTP),
)
