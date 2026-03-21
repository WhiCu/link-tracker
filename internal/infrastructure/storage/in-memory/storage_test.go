package inmemory

import (
	"context"
	"net/url"
	"testing"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"

	. "github.com/smartystreets/goconvey/convey"
)

func TestStorage(t *testing.T) {
	log := logger.NewNOPSlog()

	Convey("In-Memory Storage", t, func() {
		store := NewStorage(log)
		ctx := context.Background()

		Convey("AddChat", func() {
			Convey("Успешное добавление чата", func() {
				err := store.AddChat(ctx, 1)
				So(err, ShouldBeNil)
				exists, existsErr := store.ChatExists(ctx, 1)
				So(existsErr, ShouldBeNil)
				So(exists, ShouldBeTrue)
			})

			Convey("Повторное добавление чата - ошибка", func() {
				_ = store.AddChat(ctx, 1)
				err := store.AddChat(ctx, 1)
				So(err, ShouldEqual, srgerror.ErrChatAlreadyExists)
			})
		})

		Convey("RemoveChat", func() {
			Convey("Успешное удаление чата", func() {
				_ = store.AddChat(ctx, 1)
				err := store.RemoveChat(ctx, 1)
				So(err, ShouldBeNil)
				exists, existsErr := store.ChatExists(ctx, 1)
				So(existsErr, ShouldBeNil)
				So(exists, ShouldBeFalse)
			})

			Convey("Удаление несуществующего чата - ошибка", func() {
				err := store.RemoveChat(ctx, 999)
				So(err, ShouldEqual, srgerror.ErrChatNotFound)
			})
		})

		Convey("ChatExists", func() {
			Convey("Существующий чат", func() {
				_ = store.AddChat(ctx, 1)
				exists, err := store.ChatExists(ctx, 1)
				So(err, ShouldBeNil)
				So(exists, ShouldBeTrue)
			})

			Convey("Несуществующий чат", func() {
				exists, err := store.ChatExists(ctx, 999)
				So(err, ShouldBeNil)
				So(exists, ShouldBeFalse)
			})
		})

		Convey("AddLink", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")

			Convey("Успешное добавление ссылки", func() {
				_ = store.AddChat(ctx, 1)
				link := domain.Link{URL: *githubURL, Tags: []string{"tag1"}}
				added, err := store.AddLink(ctx, 1, link)
				So(err, ShouldBeNil)
				So(added, ShouldNotBeNil)
				So(added.ID, ShouldBeGreaterThan, 0)
				So(added.Tags, ShouldResemble, []string{"tag1"})
			})

			Convey("Добавление ссылки в несуществующий чат", func() {
				link := domain.Link{URL: *githubURL}
				added, err := store.AddLink(ctx, 999, link)
				So(err, ShouldEqual, srgerror.ErrChatNotFound)
				So(added, ShouldBeNil)
			})

			Convey("Повторное добавление ссылки", func() {
				_ = store.AddChat(ctx, 1)
				link := domain.Link{URL: *githubURL}
				_, _ = store.AddLink(ctx, 1, link)

				added, err := store.AddLink(ctx, 1, link)
				So(err, ShouldEqual, srgerror.ErrLinkAlreadyExists)
				So(added, ShouldBeNil)
			})
		})

		Convey("RemoveLink", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")

			Convey("Успешное удаление ссылки", func() {
				_ = store.AddChat(ctx, 1)
				link := domain.Link{URL: *githubURL}
				_, _ = store.AddLink(ctx, 1, link)

				removed, err := store.RemoveLink(ctx, 1, *githubURL)
				So(err, ShouldBeNil)
				So(removed, ShouldNotBeNil)
			})

			Convey("Удаление ссылки из несуществующего чата", func() {
				removed, err := store.RemoveLink(ctx, 999, *githubURL)
				So(err, ShouldEqual, srgerror.ErrChatNotFound)
				So(removed, ShouldBeNil)
			})

			Convey("Удаление несуществующей ссылки", func() {
				_ = store.AddChat(ctx, 1)
				removed, err := store.RemoveLink(ctx, 1, *githubURL)
				So(err, ShouldEqual, srgerror.ErrLinkNotFound)
				So(removed, ShouldBeNil)
			})
		})

		Convey("GetLinks", func() {
			Convey("Получение ссылок из пустого чата", func() {
				_ = store.AddChat(ctx, 1)
				links, err := store.GetLinks(ctx, 1)
				So(err, ShouldBeNil)
				So(links, ShouldHaveLength, 0)
			})

			Convey("Получение ссылок из несуществующего чата", func() {
				links, err := store.GetLinks(ctx, 999)
				So(err, ShouldEqual, srgerror.ErrChatNotFound)
				So(links, ShouldBeNil)
			})

			Convey("Получение нескольких ссылок", func() {
				_ = store.AddChat(ctx, 1)
				u1, _ := url.Parse("https://github.com/user/repo1")
				u2, _ := url.Parse("https://github.com/user/repo2")
				_, _ = store.AddLink(ctx, 1, domain.Link{URL: *u1})
				_, _ = store.AddLink(ctx, 1, domain.Link{URL: *u2})

				links, err := store.GetLinks(ctx, 1)
				So(err, ShouldBeNil)
				So(links, ShouldHaveLength, 2)
			})
		})

		Convey("GetLinksToCheck", func() {
			Convey("Получение ссылок всех чатов", func() {
				_ = store.AddChat(ctx, 1)
				_ = store.AddChat(ctx, 2)
				u1, _ := url.Parse("https://github.com/user/repo1")
				u2, _ := url.Parse("https://github.com/user/repo2")
				_, _ = store.AddLink(ctx, 1, domain.Link{URL: *u1})
				_, _ = store.AddLink(ctx, 2, domain.Link{URL: *u2})

				allLinks := map[int64][]domain.Link{}
				err := store.GetLinksToCheck(ctx, 100, func(chatLinks map[int64][]domain.Link) error {
					for chatID, links := range chatLinks {
						allLinks[chatID] = append(allLinks[chatID], links...)
					}
					return nil
				})
				So(err, ShouldBeNil)
				So(allLinks, ShouldHaveLength, 2)
				So(allLinks[1], ShouldHaveLength, 1)
				So(allLinks[2], ShouldHaveLength, 1)
			})
		})

		Convey("UpdateLinkLastChecked", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")

			Convey("Успешное обновление времени проверки", func() {
				_ = store.AddChat(ctx, 1)
				_, _ = store.AddLink(ctx, 1, domain.Link{URL: *githubURL, LastCheckedAt: time.Now().Add(-1 * time.Hour)})

				newTime := time.Now()
				err := store.UpdateLinkLastChecked(ctx, *githubURL)
				So(err, ShouldBeNil)

				links, _ := store.GetLinks(ctx, 1)
				So(links[0].LastCheckedAt.Unix(), ShouldBeGreaterThanOrEqualTo, newTime.Unix()-1)
			})

			Convey("Обновление для несуществующего чата", func() {
				err := store.UpdateLinkLastChecked(ctx, *githubURL)
				So(err, ShouldEqual, srgerror.ErrLinkNotFound)
			})

			Convey("Обновление для несуществующей ссылки", func() {
				_ = store.AddChat(ctx, 1)
				err := store.UpdateLinkLastChecked(ctx, *githubURL)
				So(err, ShouldEqual, srgerror.ErrLinkNotFound)
			})
		})
	})
}
