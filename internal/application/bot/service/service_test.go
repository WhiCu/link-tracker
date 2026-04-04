package service

import (
	"errors"
	"net/url"
	"testing"

	"github.com/whicu-modules/logger"
	boterrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/service/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"

	. "github.com/smartystreets/goconvey/convey"
)

func TestBotService(t *testing.T) {
	log := logger.NewNOPSlog()
	ctx := t.Context()

	var client *mocks.Client
	var svc *Service

	Convey("Bot Service", t, func() {
		client = mocks.NewClient(t)
		svc = New(log, client)

		Convey("RegisterChat", func() {
			Convey("Успешная регистрация чата", func() {
				client.EXPECT().RegisterChat(ctx, int64(1)).Return(nil)

				err := svc.RegisterChat(ctx, 1)
				So(err, ShouldBeNil)
			})

			Convey("Чат уже зарегистрирован", func() {
				client.EXPECT().RegisterChat(ctx, int64(1)).Return(boterrors.ErrChatAlreadyRegistered)

				err := svc.RegisterChat(ctx, 1)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldEqual, boterrors.UserMessage(boterrors.ErrChatAlreadyRegistered))
			})

			Convey("Сетевая ошибка при регистрации", func() {
				client.EXPECT().RegisterChat(ctx, int64(1)).Return(boterrors.ErrNetwork)

				err := svc.RegisterChat(ctx, 1)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldEqual, boterrors.UserMessage(boterrors.ErrNetwork))
			})
		})

		Convey("DeleteChat", func() {
			Convey("Успешное удаление чата", func() {
				client.EXPECT().DeleteChat(ctx, int64(1)).Return(nil)

				err := svc.DeleteChat(ctx, 1)
				So(err, ShouldBeNil)
			})

			Convey("Чат не найден при удалении", func() {
				client.EXPECT().DeleteChat(ctx, int64(1)).Return(boterrors.ErrChatNotFound)

				err := svc.DeleteChat(ctx, 1)
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldEqual, boterrors.UserMessage(boterrors.ErrChatNotFound))
			})
		})

		Convey("GetLinks", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")
			soURL, _ := url.Parse("https://stackoverflow.com/questions/12345")

			links := []domain.Link{
				{ID: 1, URL: *githubURL, Tags: []string{"work", "go"}},
				{ID: 2, URL: *soURL, Tags: []string{"go", "api"}},
			}

			Convey("Получение всех ссылок без фильтрации", func() {
				client.EXPECT().GetLinks(ctx, int64(1)).Return(links, nil)

				result, err := svc.GetLinks(ctx, 1, nil)
				So(err, ShouldBeNil)
				So(result, ShouldHaveLength, 2)
			})

			Convey("Фильтрация по тегу 'work'", func() {
				client.EXPECT().GetLinks(ctx, int64(1)).Return(links, nil)

				result, err := svc.GetLinks(ctx, 1, []string{"work"})
				So(err, ShouldBeNil)
				So(result, ShouldHaveLength, 1)
				So(result[0].URL.String(), ShouldEqual, "https://github.com/user/repo")
			})

			Convey("Фильтрация по тегу 'go' возвращает обе ссылки", func() {
				client.EXPECT().GetLinks(ctx, int64(1)).Return(links, nil)

				result, err := svc.GetLinks(ctx, 1, []string{"go"})
				So(err, ShouldBeNil)
				So(result, ShouldHaveLength, 2)
			})

			Convey("Пустой список ссылок", func() {
				client.EXPECT().GetLinks(ctx, int64(1)).Return([]domain.Link{}, nil)

				result, err := svc.GetLinks(ctx, 1, nil)
				So(err, ShouldBeNil)
				So(result, ShouldHaveLength, 0)
			})

			Convey("Ошибка при получении ссылок", func() {
				client.EXPECT().GetLinks(ctx, int64(1)).Return(nil, boterrors.ErrChatNotFound)

				result, err := svc.GetLinks(ctx, 1, nil)
				So(err, ShouldNotBeNil)
				So(result, ShouldBeNil)
			})
		})

		Convey("AddLink", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")

			Convey("Успешное добавление ссылки с тегами", func() {
				client.EXPECT().AddLink(ctx, int64(1), *githubURL, []string{"work"}).
					Return(&domain.Link{ID: 1, URL: *githubURL, Tags: []string{"work"}}, nil)

				link, err := svc.AddLink(ctx, 1, *githubURL, []string{"work"}, []string{})
				So(err, ShouldBeNil)
				So(link, ShouldNotBeNil)
				So(link.URL.String(), ShouldEqual, "https://github.com/user/repo")
				So(link.Tags, ShouldResemble, []string{"work"})
			})

			Convey("Ссылка уже отслеживается", func() {
				client.EXPECT().AddLink(ctx, int64(1), *githubURL, []string(nil)).
					Return(nil, boterrors.ErrLinkAlreadyTracked)

				link, err := svc.AddLink(ctx, 1, *githubURL, nil, nil)
				So(err, ShouldNotBeNil)
				So(link, ShouldBeNil)
				So(err.Error(), ShouldEqual, boterrors.UserMessage(boterrors.ErrLinkAlreadyTracked))
			})
		})

		Convey("DeleteLink", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")

			Convey("Успешное удаление ссылки", func() {
				client.EXPECT().DeleteLink(ctx, int64(1), *githubURL).
					Return(&domain.Link{ID: 1, URL: *githubURL}, nil)

				link, err := svc.DeleteLink(ctx, 1, *githubURL)
				So(err, ShouldBeNil)
				So(link, ShouldNotBeNil)
			})

			Convey("Ссылка не найдена при удалении", func() {
				client.EXPECT().DeleteLink(ctx, int64(1), *githubURL).
					Return(nil, boterrors.ErrLinkNotFound)

				link, err := svc.DeleteLink(ctx, 1, *githubURL)
				So(err, ShouldNotBeNil)
				So(link, ShouldBeNil)
				So(err.Error(), ShouldEqual, boterrors.UserMessage(boterrors.ErrLinkNotFound))
			})

			Convey("Неизвестная ошибка", func() {
				client.EXPECT().DeleteLink(ctx, int64(1), *githubURL).
					Return(nil, errors.New("some unknown error"))

				link, err := svc.DeleteLink(ctx, 1, *githubURL)
				So(err, ShouldNotBeNil)
				So(link, ShouldBeNil)
				So(err.Error(), ShouldEqual, "Произошла непредвиденная ошибка")
			})
		})

		Convey("AddLinkTag", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")

			Convey("Успешное добавление тега к ссылке", func() {
				client.EXPECT().AddLinkTag(ctx, int64(1), *githubURL, "bug").Return(nil)

				err := svc.AddLinkTag(ctx, 1, *githubURL, "bug")
				So(err, ShouldBeNil)
			})

			Convey("Тег уже добавлен к ссылке", func() {
				client.EXPECT().AddLinkTag(ctx, int64(1), *githubURL, "bug").Return(boterrors.ErrTagAlreadyExists)

				err := svc.AddLinkTag(ctx, 1, *githubURL, "bug")
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldEqual, boterrors.UserMessage(boterrors.ErrTagAlreadyExists))
			})

			Convey("Ссылка не найдена при добавлении тега", func() {
				client.EXPECT().AddLinkTag(ctx, int64(1), *githubURL, "bug").Return(boterrors.ErrLinkNotFound)

				err := svc.AddLinkTag(ctx, 1, *githubURL, "bug")
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldEqual, boterrors.UserMessage(boterrors.ErrLinkNotFound))
			})
		})

		Convey("RemoveLinkTag", func() {
			githubURL, _ := url.Parse("https://github.com/user/repo")

			Convey("Успешное удаление тега у ссылки", func() {
				client.EXPECT().RemoveLinkTag(ctx, int64(1), *githubURL, "bug").Return(nil)

				err := svc.RemoveLinkTag(ctx, 1, *githubURL, "bug")
				So(err, ShouldBeNil)
			})

			Convey("Тег не найден у ссылки", func() {
				client.EXPECT().RemoveLinkTag(ctx, int64(1), *githubURL, "bug").Return(boterrors.ErrTagNotFound)

				err := svc.RemoveLinkTag(ctx, 1, *githubURL, "bug")
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldEqual, boterrors.UserMessage(boterrors.ErrTagNotFound))
			})

			Convey("Ссылка не найдена при удалении тега", func() {
				client.EXPECT().RemoveLinkTag(ctx, int64(1), *githubURL, "bug").Return(boterrors.ErrLinkNotFound)

				err := svc.RemoveLinkTag(ctx, 1, *githubURL, "bug")
				So(err, ShouldNotBeNil)
				So(err.Error(), ShouldEqual, boterrors.UserMessage(boterrors.ErrLinkNotFound))
			})
		})
	})
}
