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

			Convey("Should create a logger with file and console handlers", func() {
				cfg := config.LoggerConfig{
					Level:    "info",
					Path:     filepath.Join(tmpDir, "test.log"),
					Size:     10,
					Age:      1,
					Backups:  1,
					Compress: false,
				}

				logInstance, closer, loggerErr := logger.GetLogger(cfg)
				So(loggerErr, ShouldBeNil)
				t.Cleanup(func() {
					_ = closer.Close()
				})
				So(logInstance, ShouldNotBeNil)
			})

			Convey("Should write log entries to the file", func() {
				logFile := filepath.Join(tmpDir, "test.log")
				cfg := config.LoggerConfig{
					Level:    "debug",
					Path:     logFile,
					Size:     10,
					Age:      1,
					Backups:  1,
					Compress: false,
				}

				logInstance, closer, loggerErr := logger.GetLogger(cfg)
				So(loggerErr, ShouldBeNil)
				t.Cleanup(func() {
					_ = closer.Close()
				})

				logInstance.Info("test message from convey")

				data, readErr := os.ReadFile(logFile)
				So(readErr, ShouldBeNil)
				So(string(data), ShouldContainSubstring, "test message from convey")
			})
		})

		Convey("Without file logging", func() {
			cfg := config.LoggerConfig{
				Level: "warn",
				Path:  "",
			}

			log, closer, err := logger.GetLogger(cfg)
			So(err, ShouldBeNil)
			t.Cleanup(func() {
				_ = closer.Close()
			})
			So(log, ShouldNotBeNil)
		})

		Convey("With invalid log level", func() {
			cfg := config.LoggerConfig{
				Level: "invalid_level",
				Path:  "",
			}

			log, closer, err := logger.GetLogger(cfg)
			So(err, ShouldNotBeNil)
			So(closer, ShouldBeNil)
			So(log, ShouldBeNil)
		})
	})
}
