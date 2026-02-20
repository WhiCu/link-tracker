package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

const validYAML = `
telegram_server:
  worker_pool:
    workers: 8
    worker_buf: 200
  timeout: 30

logger:
  level: "warn"
  path: "logs/test.log"
  size: 64
  age: 3
  backups: 5
  compress: false

di:
  start_timeout: 10s
  stop_timeout: 15s
`

func TestLoad(t *testing.T) {
	Convey("Given a valid config file", t, func() {
		tmpDir := t.TempDir()
		cfgPath := filepath.Join(tmpDir, "config.yaml")
		err := os.WriteFile(cfgPath, []byte(validYAML), 0644)
		So(err, ShouldBeNil)

		Reset(func() {
			os.Unsetenv("PATH_CONFIG")
			os.Unsetenv("TELEGRAM_TOKEN")
		})

		Convey("When PATH_CONFIG is not set", func() {
			os.Unsetenv("PATH_CONFIG")

			cfg, err := config.Load()

			Convey("It should return an error", func() {
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "PATH_CONFIG is not set")
				So(cfg, ShouldBeNil)
			})
		})

		Convey("When PATH_CONFIG points to a non-existent file", func() {
			os.Setenv("PATH_CONFIG", filepath.Join(tmpDir, "nonexistent.yaml"))

			cfg, err := config.Load()

			Convey("It should return an error", func() {
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldContainSubstring, "does not exist")
				So(cfg, ShouldBeNil)
			})
		})

		Convey("When PATH_CONFIG points to an invalid YAML file", func() {
			invalidPath := filepath.Join(tmpDir, "invalid.yaml")
			err := os.WriteFile(invalidPath, []byte("{{invalid"), 0644)
			So(err, ShouldBeNil)
			os.Setenv("PATH_CONFIG", invalidPath)

			cfg, loadErr := config.Load()

			Convey("It should return an error", func() {
				So(loadErr, ShouldNotBeNil)
				So(cfg, ShouldBeNil)
			})
		})

		Convey("When PATH_CONFIG points to a valid config file", func() {
			os.Setenv("PATH_CONFIG", cfgPath)
			os.Setenv("TELEGRAM_TOKEN", "test-token-123")

			Convey("It should load the config successfully", func() {
				cfg, err := config.Load()
				So(err, ShouldBeNil)
				So(cfg, ShouldNotBeNil)
			})

			Convey("It should parse telegram server settings", func() {
				cfg, err := config.Load()
				So(err, ShouldBeNil)
				So(cfg.TelegramServer.Token, ShouldEqual, "test-token-123")
				So(cfg.TelegramServer.WorkerPool.Workers, ShouldEqual, 8)
				So(cfg.TelegramServer.WorkerPool.WorkerBuf, ShouldEqual, 200)
				So(cfg.TelegramServer.Timeout, ShouldEqual, 30)
			})

			Convey("It should parse logger settings", func() {
				cfg, err := config.Load()
				So(err, ShouldBeNil)
				So(cfg.Logger.Level, ShouldEqual, "warn")
				So(cfg.Logger.Path, ShouldEqual, "logs/test.log")
				So(cfg.Logger.Size, ShouldEqual, 64)
				So(cfg.Logger.Age, ShouldEqual, 3)
				So(cfg.Logger.Backups, ShouldEqual, 5)
				// cleanenv applies env-default:"true" over YAML false (zero value for bool)
				So(cfg.Logger.Compress, ShouldBeTrue)
			})

			Convey("It should parse DI settings", func() {
				cfg, err := config.Load()
				So(err, ShouldBeNil)
				So(cfg.DI.StartTimeout, ShouldEqual, 10*time.Second)
				So(cfg.DI.StopTimeout, ShouldEqual, 15*time.Second)
			})
		})

		Convey("When env vars override YAML values", func() {
			os.Setenv("PATH_CONFIG", cfgPath)
			os.Setenv("TELEGRAM_TOKEN", "env-token")
			os.Setenv("LOG_LEVEL", "error")
			os.Setenv("TELEGRAM_WORKERS", "32")

			Reset(func() {
				os.Unsetenv("LOG_LEVEL")
				os.Unsetenv("TELEGRAM_WORKERS")
				os.Unsetenv("PATH_CONFIG")
				os.Unsetenv("TELEGRAM_TOKEN")
			})

			cfg, err := config.Load()

			Convey("It should use env var values over YAML values", func() {
				So(err, ShouldBeNil)
				So(cfg.TelegramServer.Token, ShouldEqual, "env-token")
				So(cfg.Logger.Level, ShouldEqual, "error")
				So(cfg.TelegramServer.WorkerPool.Workers, ShouldEqual, 32)
			})
		})
	})
}

func TestMustLoad(t *testing.T) {
	Convey("MustLoad", t, func() {
		Reset(func() {
			os.Unsetenv("PATH_CONFIG")
			os.Unsetenv("TELEGRAM_TOKEN")
		})

		Convey("When config is invalid, it should panic", func() {
			os.Unsetenv("PATH_CONFIG")
			So(func() { config.MustLoad() }, ShouldPanic)
		})

		Convey("When config is valid, it should not panic", func() {
			tmpDir := t.TempDir()
			cfgPath := filepath.Join(tmpDir, "config.yaml")
			err := os.WriteFile(cfgPath, []byte(validYAML), 0644)
			So(err, ShouldBeNil)

			os.Setenv("PATH_CONFIG", cfgPath)
			os.Setenv("TELEGRAM_TOKEN", "test-token")

			var cfg *config.Config
			So(func() { cfg = config.MustLoad() }, ShouldNotPanic)
			So(cfg, ShouldNotBeNil)
		})
	})
}

func TestLoadWithDefault(t *testing.T) {
	Convey("LoadWithDefault", t, func() {
		tmpDir := t.TempDir()
		cfgPath := filepath.Join(tmpDir, "config.yaml")
		err := os.WriteFile(cfgPath, []byte(validYAML), 0644)
		So(err, ShouldBeNil)

		Reset(func() {
			os.Unsetenv("PATH_CONFIG")
			os.Unsetenv("TELEGRAM_TOKEN")
		})

		Convey("When PATH_CONFIG is not set, it should load from the default path", func() {
			os.Unsetenv("PATH_CONFIG")
			os.Setenv("TELEGRAM_TOKEN", "test-token")

			cfg, err := config.LoadWithDefault(cfgPath)
			So(err, ShouldBeNil)
			So(cfg, ShouldNotBeNil)
			So(cfg.TelegramServer.WorkerPool.Workers, ShouldEqual, 8)
		})

		Convey("When PATH_CONFIG is set, it should prefer PATH_CONFIG over default", func() {
			altYAML := `
telegram_server:
  worker_pool:
    workers: 16
    worker_buf: 50
  timeout: 10

logger:
  level: "info"
  path: "logs/alt.log"
  size: 32
  age: 1
  backups: 2
  compress: true

di:
  start_timeout: 5s
  stop_timeout: 10s
`
			altCfgPath := filepath.Join(tmpDir, "alt_config.yaml")
			err := os.WriteFile(altCfgPath, []byte(altYAML), 0644)
			So(err, ShouldBeNil)

			os.Setenv("PATH_CONFIG", altCfgPath)
			os.Setenv("TELEGRAM_TOKEN", "test-token")

			cfg, err := config.LoadWithDefault(cfgPath)
			So(err, ShouldBeNil)
			So(cfg, ShouldNotBeNil)
			So(cfg.TelegramServer.WorkerPool.Workers, ShouldEqual, 16)
		})

		Convey("When PATH_CONFIG is set to an invalid path", func() {
			invalidPath := filepath.Join(tmpDir, "invalid.yaml")
			err := os.WriteFile(invalidPath, []byte("{{invalid"), 0644)
			So(err, ShouldBeNil)
			os.Setenv("PATH_CONFIG", invalidPath)
			os.Setenv("TELEGRAM_TOKEN", "test-token")

			cfg, loadErr := config.LoadWithDefault(cfgPath)

			Convey("It should return an error", func() {
				So(loadErr, ShouldNotBeNil)
				So(cfg, ShouldBeNil)
			})
		})

		Convey("When default path does not exist and PATH_CONFIG is not set", func() {
			os.Unsetenv("PATH_CONFIG")

			cfg, err := config.LoadWithDefault("/nonexistent/path/config.yaml")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "does not exist")
			So(cfg, ShouldBeNil)
		})
	})
}

func TestMustLoadWithDefault(t *testing.T) {
	Convey("MustLoadWithDefault", t, func() {
		Reset(func() {
			os.Unsetenv("PATH_CONFIG")
			os.Unsetenv("TELEGRAM_TOKEN")
		})

		Convey("When config is invalid, it should panic", func() {
			os.Unsetenv("PATH_CONFIG")
			So(func() { config.MustLoadWithDefault("/nonexistent/config.yaml") }, ShouldPanic)
		})

		Convey("When config is valid, it should not panic", func() {
			tmpDir := t.TempDir()
			cfgPath := filepath.Join(tmpDir, "config.yaml")
			err := os.WriteFile(cfgPath, []byte(validYAML), 0644)
			So(err, ShouldBeNil)

			os.Unsetenv("PATH_CONFIG")
			os.Setenv("TELEGRAM_TOKEN", "test-token")

			var cfg *config.Config
			So(func() { cfg = config.MustLoadWithDefault(cfgPath) }, ShouldNotPanic)
			So(cfg, ShouldNotBeNil)
		})
	})
}
