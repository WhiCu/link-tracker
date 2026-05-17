package client

import (
	"context"
	"errors"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/whicu-modules/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type fakeClient struct {
	calls int
	err   error
}

func (f *fakeClient) SendUpdate(_ context.Context, _ domain.RawLinkUpdate) error {
	f.calls++
	return f.err
}

func TestFallbackClient_TC51(t *testing.T) {
	Convey("Fallback transport TC-5.1", t, func() {
		update := domain.RawLinkUpdate{ID: 1}

		Convey("Primary fails, fallback succeeds", func() {
			primary := &fakeClient{err: errors.New("primary http unavailable")}
			fallback := &fakeClient{}
			client := NewFallbackClient(primary, fallback, logger.NewNOPSlog())

			err := client.SendUpdate(t.Context(), update)

			So(err, ShouldBeNil)
			So(primary.calls, ShouldEqual, 1)
			So(fallback.calls, ShouldEqual, 1)
		})

		Convey("Primary fails, fallback fails, error is returned", func() {
			primary := &fakeClient{err: errors.New("primary http unavailable")}
			fallback := &fakeClient{err: errors.New("fallback kafka unavailable")}
			client := NewFallbackClient(primary, fallback, logger.NewNOPSlog())

			err := client.SendUpdate(t.Context(), update)

			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "primary http unavailable")
			So(err.Error(), ShouldContainSubstring, "fallback kafka unavailable")
			So(primary.calls, ShouldEqual, 1)
			So(fallback.calls, ShouldEqual, 1)
		})
	})
}
