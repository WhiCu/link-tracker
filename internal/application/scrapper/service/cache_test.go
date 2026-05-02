package service

import (
	"context"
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

type inMemoryLinksCache struct {
	data            map[int64][]domain.Link
	invalidatedChat []int64
}

func newInMemoryLinksCache() *inMemoryLinksCache {
	return &inMemoryLinksCache{data: make(map[int64][]domain.Link)}
}

func (c *inMemoryLinksCache) GetLinks(_ context.Context, chatID int64) ([]domain.Link, error) {
	links, ok := c.data[chatID]
	if !ok {
		return nil, cache.ErrCacheMiss
	}

	cp := make([]domain.Link, len(links))
	copy(cp, links)
	return cp, nil
}

func (c *inMemoryLinksCache) SetLinks(_ context.Context, chatID int64, links []domain.Link) error {
	cp := make([]domain.Link, len(links))
	copy(cp, links)
	c.data[chatID] = cp
	return nil
}

func (c *inMemoryLinksCache) InvalidateLinks(_ context.Context, chatID int64) error {
	delete(c.data, chatID)
	c.invalidatedChat = append(c.invalidatedChat, chatID)
	return nil
}

func TestServiceLinksCacheGetAndInvalidate(t *testing.T) {
	Convey("Service cache behavior", t, func() {
		ctx := t.Context()
		store := mocks.NewStorage(t)
		cache := newInMemoryLinksCache()
		svc := &Service{storage: store, cache: cache, log: logger.NewNOPSlog()}

		githubURL, _ := url.Parse("https://github.com/org/repo")

		Convey("GetLinks stores result and serves subsequent calls from cache", func() {
			expected := []domain.Link{{ID: 10, URL: *githubURL, LastCheckedAt: time.Now()}}
			store.EXPECT().GetLinks(mock.Anything, int64(1)).Return(expected, nil).Once()

			first, firstErr := svc.GetLinks(ctx, 1)
			So(firstErr, ShouldBeNil)
			So(first, ShouldHaveLength, 1)

			second, secondErr := svc.GetLinks(ctx, 1)
			So(secondErr, ShouldBeNil)
			So(second, ShouldHaveLength, 1)
			So(second[0].URL.String(), ShouldEqual, "https://github.com/org/repo")
		})

		Convey("AddLink invalidates cache for chat", func() {
			cache.data[1] = []domain.Link{{ID: 1, URL: *githubURL, LastCheckedAt: time.Now()}}
			store.EXPECT().ChatExists(mock.Anything, int64(1)).Return(true, nil).Once()
			store.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything).Return(&domain.Link{ID: 2, URL: *githubURL}, nil).Once()

			_, err := svc.AddLink(ctx, 1, *githubURL, nil, nil)
			So(err, ShouldBeNil)
			_, exists := cache.data[1]
			So(exists, ShouldBeFalse)
			So(cache.invalidatedChat, ShouldContain, int64(1))
		})

		Convey("RemoveLink invalidates cache for chat", func() {
			cache.data[1] = []domain.Link{{ID: 1, URL: *githubURL, LastCheckedAt: time.Now()}}
			store.EXPECT().ChatExists(mock.Anything, int64(1)).Return(true, nil).Once()
			store.EXPECT().RemoveLink(mock.Anything, int64(1), *githubURL).Return(&domain.Link{ID: 1, URL: *githubURL}, nil).Once()

			_, err := svc.RemoveLink(ctx, 1, *githubURL)
			So(err, ShouldBeNil)
			_, exists := cache.data[1]
			So(exists, ShouldBeFalse)
			So(cache.invalidatedChat, ShouldContain, int64(1))
		})
	})
}
