package logger_test

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"
)

func TestGetLogger(t *testing.T) {
	Convey("GetLogger", t, func() {
		Convey("With file logging", func() {
			tmpDir := t.TempDir()
			logFile := filepath.Join(os.TempDir(), "test-logger-"+filepath.Base(tmpDir)+".log")
			t.Cleanup(func() {
				_ = os.Remove(logFile)
			})

			Convey("Should create a logger with file and console handlers", func() {
				cfg := config.LoggerConfig{
					Level:    "info",
					Path:     logFile,
					Size:     10,
					Age:      1,
					Backups:  1,
					Compress: false,
				}

				loggerInstance, loggerErr := logger.GetLogger(cfg)
				So(loggerErr, ShouldBeNil)
				So(loggerInstance, ShouldNotBeNil)
			})

			Convey("Should write log entries to the file", func() {
				cfg := config.LoggerConfig{
					Level:    "debug",
					Path:     logFile,
					Size:     10,
					Age:      1,
					Backups:  1,
					Compress: false,
				}

				log, err := logger.GetLogger(cfg)
				So(err, ShouldBeNil)

				log.Info("test message from convey")

				data, err := os.ReadFile(logFile)
				So(err, ShouldBeNil)
				So(string(data), ShouldContainSubstring, "test message from convey")
			})
		})

		Convey("Without file logging", func() {
			cfg := config.LoggerConfig{
				Level: "warn",
				Path:  "",
			}

			log, err := logger.GetLogger(cfg)
			So(err, ShouldBeNil)
			So(log, ShouldNotBeNil)
		})

		Convey("With invalid log level", func() {
			cfg := config.LoggerConfig{
				Level: "invalid_level",
				Path:  "",
			}

			log, err := logger.GetLogger(cfg)
			So(err, ShouldNotBeNil)
			So(log, ShouldBeNil)
		})
	})
}
