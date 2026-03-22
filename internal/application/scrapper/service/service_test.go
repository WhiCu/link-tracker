package service

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/stretchr/testify/mock"

	srverror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"

	. "github.com/smartystreets/goconvey/convey"
)

func newServiceWithMock(t *testing.T) (*Service, *mocks.Storage) {
	t.Helper()
	store := mocks.NewStorage(t)
	svc := &Service{storage: store, log: logger.NewNOPSlog()}
	return svc, store
}

func TestScrapperService(t *testing.T) {
	Convey("Scrapper Service", t, func() {
		ctx := context.Background()
		svc, store := newServiceWithMock(t)
		Convey("RegisterChat", func() {
			Convey("Успешная регистрация чата", func() {

				store.EXPECT().AddChat(mock.Anything, int64(1)).Return(nil)

				err := svc.RegisterChat(ctx, 1)
				So(err, ShouldBeNil)
			})

			Convey("Повторная регистрация чата возвращает ошибку", func() {
				store.EXPECT().AddChat(mock.Anything, int64(1)).Return(srverror.ErrChatAlreadyExists)

				err := svc.RegisterChat(ctx, 1)
				So(err, ShouldNotBeNil)
				So(errors.Is(err, srverror.ErrChatAlreadyExists), ShouldBeTrue)
			})
		})

		Convey("DeleteChat", func() {
			Convey("Успешное удаление чата", func() {
				store.EXPECT().RemoveChat(mock.Anything, int64(1)).Return(nil)

				err := svc.DeleteChat(ctx, 1)
				So(err, ShouldBeNil)
			})

			Convey("Удаление несуществующего чата", func() {
				store.EXPECT().RemoveChat(mock.Anything, int64(999)).Return(srverror.ErrChatNotFound)

				err := svc.DeleteChat(ctx, 999)
				So(err, ShouldNotBeNil)
				So(errors.Is(err, srverror.ErrChatNotFound), ShouldBeTrue)
			})
		})

		Convey("AddLink", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")
			invalidURL, _ := url.Parse("https://example.com/page")

			Convey("Успешное добавление ссылки на GitHub", func() {
				added := &domain.Link{ID: 1, URL: *githubURL, Tags: []string{"tag1"}}
				store.EXPECT().ChatExists(mock.Anything, int64(1)).Return(true, nil)
				store.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything).Return(added, nil)

				link, err := svc.AddLink(ctx, 1, *githubURL, []string{"tag1"}, nil)
				So(err, ShouldBeNil)
				So(link, ShouldNotBeNil)
				So(link.URL.String(), ShouldEqual, "https://github.com/user/repo")
				So(link.Tags, ShouldResemble, []string{"tag1"})
			})

			Convey("Добавление ссылки с неподдерживаемым хостом", func() {

				link, err := svc.AddLink(ctx, 1, *invalidURL, nil, nil)
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, srverror.ErrHostNotSupported)
				So(link, ShouldBeNil)
			})

			Convey("Добавление ссылки в несуществующий чат", func() {
				store.EXPECT().ChatExists(mock.Anything, int64(999)).Return(false, nil)

				link, err := svc.AddLink(ctx, 999, *githubURL, nil, nil)
				So(err, ShouldNotBeNil)
				So(errors.Is(err, srverror.ErrChatNotFound), ShouldBeTrue)
				So(link, ShouldBeNil)
			})

			Convey("Повторное добавление ссылки", func() {
				store.EXPECT().ChatExists(mock.Anything, int64(1)).Return(true, nil)
				store.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything).Return(nil, srverror.ErrLinkAlreadyExists)

				link, err := svc.AddLink(ctx, 1, *githubURL, nil, nil)
				So(err, ShouldNotBeNil)
				So(errors.Is(err, srverror.ErrLinkAlreadyExists), ShouldBeTrue)
				So(link, ShouldBeNil)
			})
		})

		Convey("RemoveLink", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")

			Convey("Успешное удаление ссылки", func() {
				removed := &domain.Link{ID: 1, URL: *githubURL}
				store.EXPECT().ChatExists(mock.Anything, int64(1)).Return(true, nil)
				store.EXPECT().RemoveLink(mock.Anything, int64(1), *githubURL).Return(removed, nil)

				result, err := svc.RemoveLink(ctx, 1, *githubURL)
				So(err, ShouldBeNil)
				So(result, ShouldNotBeNil)
				So(result.URL.String(), ShouldEqual, "https://github.com/user/repo")
			})

			Convey("Удаление ссылки из несуществующего чата", func() {
				store.EXPECT().ChatExists(mock.Anything, int64(999)).Return(false, nil)

				result, err := svc.RemoveLink(ctx, 999, *githubURL)
				So(err, ShouldNotBeNil)
				So(errors.Is(err, srverror.ErrChatNotFound), ShouldBeTrue)
				So(result, ShouldBeNil)
			})

			Convey("Удаление несуществующей ссылки", func() {
				store.EXPECT().ChatExists(mock.Anything, int64(1)).Return(true, nil)
				store.EXPECT().RemoveLink(mock.Anything, int64(1), *githubURL).Return(nil, srverror.ErrLinkNotFound)

				result, err := svc.RemoveLink(ctx, 1, *githubURL)
				So(err, ShouldNotBeNil)
				So(errors.Is(err, srverror.ErrLinkNotFound), ShouldBeTrue)
				So(result, ShouldBeNil)
			})
		})

		Convey("GetLinks", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")

			Convey("Получение ссылок из зарегистрированного чата", func() {
				store.EXPECT().GetLinks(mock.Anything, int64(1)).Return([]domain.Link{{ID: 1, URL: *githubURL}}, nil)

				links, err := svc.GetLinks(ctx, 1)
				So(err, ShouldBeNil)
				So(links, ShouldHaveLength, 1)
				So(links[0].URL.String(), ShouldEqual, "https://github.com/user/repo")
			})

			Convey("Получение ссылок из пустого чата", func() {
				store.EXPECT().GetLinks(mock.Anything, int64(1)).Return([]domain.Link{}, nil)

				links, err := svc.GetLinks(ctx, 1)
				So(err, ShouldBeNil)
				So(links, ShouldHaveLength, 0)
			})

			Convey("Получение ссылок из несуществующего чата", func() {
				store.EXPECT().GetLinks(mock.Anything, int64(999)).Return(nil, srverror.ErrChatNotFound)

				links, err := svc.GetLinks(ctx, 999)
				So(err, ShouldNotBeNil)
				So(links, ShouldBeNil)
			})
		})

		Convey("IsHostSupported", func() {
			Convey("GitHub поддерживается", func() {
				So(IsHostSupported("github.com"), ShouldBeTrue)
			})

			Convey("StackOverflow поддерживается", func() {
				So(IsHostSupported("stackoverflow.com"), ShouldBeTrue)
			})

			Convey("Неизвестный хост не поддерживается", func() {
				So(IsHostSupported("example.com"), ShouldBeFalse)
			})
		})

		Convey("Работа с удалённым чатом", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")

			Convey("Добавление ссылки в удалённый чат - ошибка", func() {
				deletedChatSvc, deletedChatStore := newServiceWithMock(t)
				deletedChatStore.EXPECT().ChatExists(mock.Anything, int64(1)).Return(false, nil)

				link, err := deletedChatSvc.AddLink(ctx, 1, *githubURL, nil, nil)
				So(err, ShouldNotBeNil)
				So(errors.Is(err, srverror.ErrChatNotFound), ShouldBeTrue)
				So(link, ShouldBeNil)
			})
		})
	})
}
