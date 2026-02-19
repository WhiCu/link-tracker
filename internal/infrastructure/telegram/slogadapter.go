package telegram

import (
	"fmt"
	"log/slog"
)

// SlogLogger адаптирует *slog.Logger для интерфейса telegram-bot-api (Println/Printf).
type SlogLogger struct {
	Logger *slog.Logger
}

func (l *SlogLogger) Println(v ...interface{}) {
	l.Logger.Debug(fmt.Sprint(v...))
}

func (l *SlogLogger) Printf(format string, v ...interface{}) {
	l.Logger.Debug(fmt.Sprintf(format, v...))
}
