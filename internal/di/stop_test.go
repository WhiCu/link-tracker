package di_test

import (
	"errors"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/di"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.uber.org/fx"
)

func TestDelayedStopApplication(t *testing.T) {
	Convey("DelayedStopApplication", t, func() {
		Convey("Should call Shutdown after the configured delay", func() {
			cfg := config.DelayedStop{Delay: 1 * time.Millisecond}
			shutdowner := &fakeShutdowner{}

			err := di.DelayedStopApplication(cfg, shutdowner)
			So(err, ShouldBeNil)
			So(shutdowner.called, ShouldBeTrue)
		})

		Convey("Should propagate shutdown error", func() {
			cfg := config.DelayedStop{Delay: 1 * time.Millisecond}
			shutdowner := &fakeShutdownerErr{}

			err := di.DelayedStopApplication(cfg, shutdowner)
			So(err, ShouldNotBeNil)
		})
	})
}

func TestStopFxModule(t *testing.T) {
	Convey("StopFxModule should return a non-nil fx.Option", t, func() {
		opt := di.StopFxModule()
		So(opt, ShouldNotBeNil)
	})
}

type fakeShutdowner struct {
	called bool
}

func (f *fakeShutdowner) Shutdown(opts ...fx.ShutdownOption) error {
	f.called = true
	return nil
}

type fakeShutdownerErr struct{}

func (f *fakeShutdownerErr) Shutdown(opts ...fx.ShutdownOption) error {
	return errors.New("shutdown failed")
}
