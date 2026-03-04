package telegram

import (
	"fmt"
	"log/slog"
)

type SlogLogger struct {
	Logger *slog.Logger
}

func (l *SlogLogger) Println(v ...interface{}) {
	l.Logger.Debug(fmt.Sprint(v...))
}

func (l *SlogLogger) Printf(format string, v ...interface{}) {
	l.Logger.Debug(fmt.Sprintf(format, v...))
}
