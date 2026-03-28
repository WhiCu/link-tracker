package logger_test

import (
	"context"
	"log/slog"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"
)

func TestMustInitLogger(t *testing.T) {
	Convey("MustInitLogger", t, func() {
		Convey("With valid log levels", func() {
			levels := []struct {
				name     string
				expected slog.Level
			}{
				{"debug", slog.LevelDebug},
				{"info", slog.LevelInfo},
				{"warn", slog.LevelWarn},
				{"error", slog.LevelError},
			}

			for _, lvl := range levels {
				Convey("Level '"+lvl.name+"' should create a handler", func() {
					handler, err := logger.InitLogger(lvl.name)
					So(err, ShouldBeNil)
					So(handler, ShouldNotBeNil)
					So(handler.Enabled(context.Background(), lvl.expected), ShouldBeTrue)
				})
			}
		})

		Convey("With invalid level", func() {
			Convey("Unknown level should return an error", func() {
				handler, err := logger.InitLogger("trace")
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "trace")
				So(err.Error(), ShouldContainSubstring, "not in")
				So(handler, ShouldBeNil)
			})

			Convey("Empty level should return an error", func() {
				handler, err := logger.InitLogger("")
				So(err, ShouldNotBeNil)
				So(handler, ShouldBeNil)
			})
		})

		Convey("Level filtering", func() {
			Convey("Debug handler should enable debug level", func() {
				handler, err := logger.InitLogger("debug")
				So(err, ShouldBeNil)
				So(handler.Enabled(context.Background(), slog.LevelDebug), ShouldBeTrue)
			})

			Convey("Error handler should not enable debug level", func() {
				handler, err := logger.InitLogger("error")
				So(err, ShouldBeNil)
				So(handler.Enabled(context.Background(), slog.LevelDebug), ShouldBeFalse)
			})

			Convey("Info handler should not enable debug but should enable info", func() {
				handler, err := logger.InitLogger("info")
				So(err, ShouldBeNil)
				So(handler.Enabled(context.Background(), slog.LevelDebug), ShouldBeFalse)
				So(handler.Enabled(context.Background(), slog.LevelInfo), ShouldBeTrue)
			})
		})
	})
}
