package telegram_test

import (
	"bytes"
	"log/slog"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/telegram"
)

func TestSlogLogger(t *testing.T) {
	Convey("SlogLogger", t, func() {
		buf := &bytes.Buffer{}
		log := slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}))
		slogLg := &telegram.SlogLogger{Logger: log}

		Convey("Println", func() {
			Convey("Should write a debug log entry", func() {
				slogLg.Println("hello", "world")
				So(buf.String(), ShouldContainSubstring, "helloworld")
				So(buf.String(), ShouldContainSubstring, "level=DEBUG")
			})
		})

		Convey("Println with single argument", func() {
			slogLg.Println("single")
			So(buf.String(), ShouldContainSubstring, "single")
		})

		Convey("Printf", func() {
			Convey("Should write a formatted debug log entry", func() {
				slogLg.Printf("value: %d, name: %s", 42, "test")
				So(buf.String(), ShouldContainSubstring, "value: 42, name: test")
				So(buf.String(), ShouldContainSubstring, "level=DEBUG")
			})
		})

		Convey("Printf with no args", func() {
			slogLg.Printf("no args here")
			So(buf.String(), ShouldContainSubstring, "no args here")
		})
	})
}
