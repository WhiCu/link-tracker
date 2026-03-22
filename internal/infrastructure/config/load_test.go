package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

const testStructYAML = `
service:
  timeout: 15s
  retries: 3
logger:
  level: "warn"
  compress: false
`

type testServiceConfig struct {
	Timeout time.Duration `yaml:"timeout" env:"TEST_TIMEOUT" env-default:"5s"`
	Retries int           `yaml:"retries" env:"TEST_RETRIES" env-default:"1"`
}

type testLoggerConfig struct {
	Level    string `yaml:"level" env:"TEST_LOG_LEVEL" env-default:"info"`
	Compress bool   `yaml:"compress" env:"TEST_LOG_COMPRESS" env-default:"true"`
}

type testConfig struct {
	Token   string            `env:"TEST_TOKEN" env-required:"true"`
	Service testServiceConfig `yaml:"service"`
	Logger  testLoggerConfig  `yaml:"logger"`
}

func unsetEnv(keys ...string) {
	for _, key := range keys {
		os.Unsetenv(key)
	}
}

func TestLoad(t *testing.T) {
	Convey("Load", t, func() {
		tmpDir := t.TempDir()
		cfgPath := filepath.Join(tmpDir, "config.yaml")
		err := os.WriteFile(cfgPath, []byte(testStructYAML), 0644)
		So(err, ShouldBeNil)

		Reset(func() {
			unsetEnv("PATH_CONFIG", "TEST_TOKEN")
		})

		Convey("When PATH_CONFIG is not set", func() {
			os.Unsetenv("PATH_CONFIG")

			cfg, loadErr := config.Load[testConfig]()

			So(loadErr, ShouldNotBeNil)
			So(loadErr.Error(), ShouldContainSubstring, "PATH_CONFIG is not set")
			So(cfg, ShouldBeNil)
		})

		Convey("When PATH_CONFIG points to a non-existent file", func() {
			t.Setenv("PATH_CONFIG", filepath.Join(tmpDir, "nonexistent.yaml"))

			cfg, loadErr := config.Load[testConfig]()

			So(loadErr, ShouldNotBeNil)
			So(loadErr.Error(), ShouldContainSubstring, "does not exist")
			So(cfg, ShouldBeNil)
		})

		Convey("When PATH_CONFIG points to an invalid YAML file", func() {
			invalidPath := filepath.Join(tmpDir, "invalid.yaml")
			writeErr := os.WriteFile(invalidPath, []byte("{{invalid"), 0644)
			So(writeErr, ShouldBeNil)
			t.Setenv("PATH_CONFIG", invalidPath)

			cfg, loadErr := config.Load[testConfig]()

			So(loadErr, ShouldNotBeNil)
			So(cfg, ShouldBeNil)
		})

		Convey("When PATH_CONFIG points to a valid config file", func() {
			t.Setenv("PATH_CONFIG", cfgPath)
			t.Setenv("TEST_TOKEN", "test-token")

			cfg, loadErr := config.Load[testConfig]()
			So(loadErr, ShouldBeNil)
			So(cfg, ShouldNotBeNil)
		})
	})
}

func TestMustLoad(t *testing.T) {
	Convey("MustLoad", t, func() {
		Reset(func() {
			unsetEnv("PATH_CONFIG", "TEST_TOKEN")
		})

		Convey("When config is invalid, it should panic", func() {
			os.Unsetenv("PATH_CONFIG")
			So(func() { config.MustLoad[testConfig]() }, ShouldPanic)
		})

		Convey("When config is valid, it should not panic", func() {
			tmpDir := t.TempDir()
			cfgPath := filepath.Join(tmpDir, "config.yaml")
			err := os.WriteFile(cfgPath, []byte(testStructYAML), 0644)
			So(err, ShouldBeNil)

			t.Setenv("PATH_CONFIG", cfgPath)
			t.Setenv("TEST_TOKEN", "test-token")

			So(func() { _ = config.MustLoad[testConfig]() }, ShouldNotPanic)
		})
	})
}

func TestLoadWithDefault(t *testing.T) {
	Convey("LoadWithDefault with test-only struct", t, func() {
		tmpDir := t.TempDir()
		cfgPath := filepath.Join(tmpDir, "config.yaml")
		err := os.WriteFile(cfgPath, []byte(testStructYAML), 0644)
		So(err, ShouldBeNil)

		Reset(func() {
			unsetEnv("PATH_CONFIG", "TEST_TOKEN", "TEST_LOG_LEVEL", "TEST_RETRIES", "TEST_TIMEOUT", "TEST_LOG_COMPRESS")
		})

		Convey("When PATH_CONFIG is not set, it should load from the default path", func() {
			os.Unsetenv("PATH_CONFIG")
			t.Setenv("TEST_TOKEN", "test-token")

			cfg, loadErr := config.LoadWithDefault[testConfig](cfgPath)
			So(loadErr, ShouldBeNil)
			So(cfg, ShouldNotBeNil)
			So(cfg.Service.Timeout, ShouldEqual, 15*time.Second)
			So(cfg.Service.Retries, ShouldEqual, 3)
			So(cfg.Logger.Level, ShouldEqual, "warn")
		})

		Convey("When PATH_CONFIG is set, it should prefer PATH_CONFIG over default", func() {
			altYAML := `
service:
  timeout: 3s
  retries: 7
logger:
  level: "debug"
  compress: true
`
			altCfgPath := filepath.Join(tmpDir, "alt_config.yaml")
			writeErr := os.WriteFile(altCfgPath, []byte(altYAML), 0644)
			So(writeErr, ShouldBeNil)

			t.Setenv("PATH_CONFIG", altCfgPath)
			t.Setenv("TEST_TOKEN", "test-token")

			cfg, loadErr := config.LoadWithDefault[testConfig](cfgPath)
			So(loadErr, ShouldBeNil)
			So(cfg, ShouldNotBeNil)
			So(cfg.Service.Timeout, ShouldEqual, 3*time.Second)
			So(cfg.Service.Retries, ShouldEqual, 7)
			So(cfg.Logger.Level, ShouldEqual, "debug")
			So(cfg.Logger.Compress, ShouldBeTrue)
		})

		Convey("When env vars are set, they should override YAML values", func() {
			t.Setenv("PATH_CONFIG", cfgPath)
			t.Setenv("TEST_TOKEN", "test-token")
			t.Setenv("TEST_LOG_LEVEL", "error")
			t.Setenv("TEST_RETRIES", "11")
			t.Setenv("TEST_TIMEOUT", "42s")

			cfg, loadErr := config.LoadWithDefault[testConfig](cfgPath)
			So(loadErr, ShouldBeNil)
			So(cfg.Logger.Level, ShouldEqual, "error")
			So(cfg.Service.Retries, ShouldEqual, 11)
			So(cfg.Service.Timeout, ShouldEqual, 42*time.Second)
		})

		Convey("When PATH_CONFIG is set to an invalid path", func() {
			invalidPath := filepath.Join(tmpDir, "invalid.yaml")
			writeErr := os.WriteFile(invalidPath, []byte("{{invalid"), 0644)
			So(writeErr, ShouldBeNil)
			t.Setenv("PATH_CONFIG", invalidPath)
			t.Setenv("TEST_TOKEN", "test-token")

			cfg, loadErr := config.LoadWithDefault[testConfig](cfgPath)
			So(loadErr, ShouldNotBeNil)
			So(cfg, ShouldBeNil)
		})

		Convey("When default path does not exist and PATH_CONFIG is not set", func() {
			os.Unsetenv("PATH_CONFIG")

			cfg, loadErr := config.LoadWithDefault[testConfig]("/nonexistent/path/config.yaml")
			So(loadErr, ShouldNotBeNil)
			So(loadErr.Error(), ShouldContainSubstring, "does not exist")
			So(cfg, ShouldBeNil)
		})

		Convey("When required env var is missing, it should return an error", func() {
			t.Setenv("PATH_CONFIG", cfgPath)
			os.Unsetenv("TEST_TOKEN")

			cfg, loadErr := config.LoadWithDefault[testConfig](cfgPath)
			So(loadErr, ShouldNotBeNil)
			So(cfg, ShouldBeNil)
		})
	})
}

func TestMustLoadWithDefault(t *testing.T) {
	Convey("MustLoadWithDefault with test-only struct", t, func() {
		Reset(func() {
			unsetEnv("PATH_CONFIG", "TEST_TOKEN", "TEST_LOG_LEVEL", "TEST_RETRIES", "TEST_TIMEOUT", "TEST_LOG_COMPRESS")
		})

		Convey("When config is invalid, it should panic", func() {
			os.Unsetenv("PATH_CONFIG")
			So(func() { config.MustLoadWithDefault[testConfig]("/nonexistent/config.yaml") }, ShouldPanic)
		})

		Convey("When config is valid, it should not panic", func() {
			tmpDir := t.TempDir()
			cfgPath := filepath.Join(tmpDir, "config.yaml")
			err := os.WriteFile(cfgPath, []byte(testStructYAML), 0644)
			So(err, ShouldBeNil)

			os.Unsetenv("PATH_CONFIG")
			t.Setenv("TEST_TOKEN", "test-token")

			var cfg *testConfig
			So(func() { cfg = config.MustLoadWithDefault[testConfig](cfgPath) }, ShouldNotPanic)
			So(cfg, ShouldNotBeNil)
		})
	})
}
