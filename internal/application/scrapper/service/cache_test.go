package service

import (
	"net/url"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/mock"
	"github.com/whicu-modules/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/cache"
)

func TestServiceLinksCacheGetAndInvalidate(t *testing.T) {
	Convey("Service cache behavior", t, func() {
		ctx := t.Context()
		store := mocks.NewStorage(t)
		mockCache := mocks.NewLinksCache(t)
		svc := &Service{storage: store, cache: mockCache, log: logger.NewNOPSlog()}

		githubURL, _ := url.Parse("https://github.com/org/repo")

		Convey("GetLinks stores result and serves subsequent calls from cache", func() {
			expected := []domain.Link{{ID: 10, URL: *githubURL, LastCheckedAt: time.Now()}}

			mockCache.EXPECT().GetLinks(mock.Anything, int64(1)).Return(nil, cache.ErrCacheMiss).Once()
			store.EXPECT().GetLinks(mock.Anything, int64(1)).Return(expected, nil).Once()
			mockCache.EXPECT().SetLinks(mock.Anything, int64(1), expected).Return(nil).Once()

			mockCache.EXPECT().GetLinks(mock.Anything, int64(1)).Return(expected, nil).Once()

			first, firstErr := svc.GetLinks(ctx, 1)
			So(firstErr, ShouldBeNil)
			So(first, ShouldHaveLength, 1)

			second, secondErr := svc.GetLinks(ctx, 1)
			So(secondErr, ShouldBeNil)
			So(second, ShouldHaveLength, 1)
			So(second[0].URL.String(), ShouldEqual, "https://github.com/org/repo")
		})

		Convey("AddLink invalidates cache for chat", func() {
			store.EXPECT().ChatExists(mock.Anything, int64(1)).Return(true, nil).Once()
			store.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything).Return(&domain.Link{ID: 2, URL: *githubURL}, nil).Once()
			mockCache.EXPECT().InvalidateLinks(mock.Anything, int64(1)).Return(nil).Once()

			_, err := svc.AddLink(ctx, 1, *githubURL, nil, nil)
			So(err, ShouldBeNil)
		})

		Convey("RemoveLink invalidates cache for chat", func() {
			store.EXPECT().ChatExists(mock.Anything, int64(1)).Return(true, nil).Once()
			store.EXPECT().RemoveLink(mock.Anything, int64(1), *githubURL).Return(&domain.Link{ID: 1, URL: *githubURL}, nil).Once()
			mockCache.EXPECT().InvalidateLinks(mock.Anything, int64(1)).Return(nil).Once()

			_, err := svc.RemoveLink(ctx, 1, *githubURL)
			So(err, ShouldBeNil)
		})
	})
}
