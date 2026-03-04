package logger_test

import (
	"context"
	"log/slog"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"
)

func TestNOPHandler(t *testing.T) {
	Convey("NOPHandler", t, func() {
		handler := logger.NewNOPHandler()

		Convey("NewNOPHandler should create a handler", func() {
			So(handler, ShouldNotBeNil)
		})

		Convey("Enabled should return false for any level", func() {
			levels := []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError}
			for _, lvl := range levels {
				So(handler.Enabled(context.Background(), lvl), ShouldBeFalse)
			}
		})

		Convey("Handle should return nil", func() {
			err := handler.Handle(context.Background(), slog.Record{})
			So(err, ShouldBeNil)
		})

		Convey("WithAttrs should return the same handler type", func() {
			result := handler.WithAttrs([]slog.Attr{slog.String("key", "val")})
			_, ok := result.(logger.NOPHandler)
			So(ok, ShouldBeTrue)
		})

		Convey("WithGroup should return the same handler type", func() {
			result := handler.WithGroup("group")
			_, ok := result.(logger.NOPHandler)
			So(ok, ShouldBeTrue)
		})
	})
}

func TestNewNOPSlog(t *testing.T) {
	Convey("NewNOPSlog", t, func() {
		Convey("Should create a valid slog.Logger", func() {
			log := logger.NewNOPSlog()
			So(log, ShouldNotBeNil)
		})

		Convey("Should not panic when logging", func() {
			log := logger.NewNOPSlog()
			So(func() {
				log.Info("test message", slog.String("key", "value"))
				log.Debug("debug message")
				log.Warn("warn message")
				log.Error("error message")
			}, ShouldNotPanic)
		})
	})
}
