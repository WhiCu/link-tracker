package logger

import (
	"context"
	"log/slog"
)

type NOPHandler struct{}

func NewNOPHandler() NOPHandler {
	return NOPHandler{}
}

func (m NOPHandler) Enabled(_ context.Context, _ slog.Level) bool {
	return false
}

func (m NOPHandler) Handle(_ context.Context, _ slog.Record) error {
	return nil
}

func (m NOPHandler) WithAttrs(_ []slog.Attr) slog.Handler {
	return m
}

func (m NOPHandler) WithGroup(_ string) slog.Handler {
	return m
}

func NewNOPSlog() *slog.Logger {
	return slog.New(NewNOPHandler())
}
