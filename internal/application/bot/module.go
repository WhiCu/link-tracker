package bot

import (
	"log/slog"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"bot",
	fx.Decorate(func(log *slog.Logger) *slog.Logger {
		return log.With(slog.String("module", "bot")).WithGroup("bot")
	}),
	fx.Provide(NewServer),
	fx.Invoke(func(_ *Server) {}),
)
