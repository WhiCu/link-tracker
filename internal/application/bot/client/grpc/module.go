package client

import (
	"log/slog"

	"go.uber.org/fx"
)

var Module fx.Option = fx.Module(
	"bot-grpc-client",

	fx.Decorate(func(log *slog.Logger) *slog.Logger {
		return log.WithGroup("client")
	}),

	fx.Provide(New),
)
