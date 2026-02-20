package config_test

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

func TestNewDelayedStop(t *testing.T) {
	Convey("NewDelayedStop", t, func() {
		ds := config.NewDelayedStop()

		Convey("Should create a DelayedStop with 1500ms delay", func() {
			So(ds.Delay, ShouldEqual, 1500*time.Millisecond)
		})

		Convey("Should not have a zero delay", func() {
			So(ds.Delay, ShouldNotEqual, 0)
		})
	})
}
