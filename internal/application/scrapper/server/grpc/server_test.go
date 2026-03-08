package server

import (
	"context"
	"errors"
	"net/http/httptest"
	"net/url"
	"testing"

	connect "connectrpc.com/connect"
	scrappermodels "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/models"
	scrapperservice "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/service/v1serviceconnect"
	srverror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/grpc/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/mock"
)

func newGRPCTestServer(t *testing.T, svc *mocks.Service) (*httptest.Server, v1serviceconnect.ScrapperServiceClient) {
	t.Helper()
	srv, err := New(config.ServerConfig{}, logger.NewNOPSlog(), svc)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewUnstartedServer(srv.Handler)
	ts.EnableHTTP2 = true
	ts.StartTLS()

	client := v1serviceconnect.NewScrapperServiceClient(ts.Client(), ts.URL)
	return ts, client
}

func TestScrapperGRPCServer(t *testing.T) {
	githubURL, _ := url.Parse("https://github.com/user/repo")

	Convey("Scrapper gRPC Server", t, func() {
		svc := mocks.NewService(t)
		server, client := newGRPCTestServer(t, svc)
		defer server.Close()

		Convey("RegisterChat", func() {
			Convey("Успешная регистрация", func() {
				svc.EXPECT().RegisterChat(mock.Anything, int64(1)).Return(nil)

				resp, err := client.RegisterChat(context.Background(), connect.NewRequest(&scrapperservice.RegisterChatRequest{
					Id: 1,
				}))
				So(err, ShouldBeNil)
				So(resp, ShouldNotBeNil)
			})

			Convey("Чат уже существует - AlreadyExists", func() {
				svc.EXPECT().RegisterChat(mock.Anything, int64(1)).Return(srverror.ErrChatAlreadyExists)

				_, err := client.RegisterChat(context.Background(), connect.NewRequest(&scrapperservice.RegisterChatRequest{
					Id: 1,
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeAlreadyExists)
			})

			Convey("Неизвестная ошибка - Internal", func() {
				svc.EXPECT().RegisterChat(mock.Anything, int64(1)).Return(errors.New("unexpected"))

				_, err := client.RegisterChat(context.Background(), connect.NewRequest(&scrapperservice.RegisterChatRequest{
					Id: 1,
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeInternal)
			})
		})

		Convey("DeleteChat", func() {
			Convey("Успешное удаление", func() {
				svc.EXPECT().DeleteChat(mock.Anything, int64(1)).Return(nil)

				resp, err := client.DeleteChat(context.Background(), connect.NewRequest(&scrapperservice.DeleteChatRequest{
					Id: 1,
				}))
				So(err, ShouldBeNil)
				So(resp, ShouldNotBeNil)
			})

			Convey("Чат не найден - NotFound", func() {
				svc.EXPECT().DeleteChat(mock.Anything, int64(1)).Return(srverror.ErrChatNotFound)

				_, err := client.DeleteChat(context.Background(), connect.NewRequest(&scrapperservice.DeleteChatRequest{
					Id: 1,
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeNotFound)
			})
		})

		Convey("GetLinks", func() {
			Convey("Успешное получение ссылок", func() {
				svc.EXPECT().GetLinks(mock.Anything, int64(1)).
					Return([]domain.Link{{ID: 1, URL: *githubURL, Tags: []string{"work"}}}, nil)

				resp, err := client.GetLinks(context.Background(), connect.NewRequest(&scrapperservice.GetLinksRequest{
					TgChatId: 1,
				}))
				So(err, ShouldBeNil)
				So(resp.Msg.Size, ShouldEqual, 1)
				So(resp.Msg.Links, ShouldHaveLength, 1)
				So(resp.Msg.Links[0].Url, ShouldEqual, "https://github.com/user/repo")
				So(resp.Msg.Links[0].Tags, ShouldResemble, []string{"work"})
			})

			Convey("Пустой список", func() {
				svc.EXPECT().GetLinks(mock.Anything, int64(1)).
					Return([]domain.Link{}, nil)

				resp, err := client.GetLinks(context.Background(), connect.NewRequest(&scrapperservice.GetLinksRequest{
					TgChatId: 1,
				}))
				So(err, ShouldBeNil)
				So(resp.Msg.Size, ShouldEqual, 0)
				So(resp.Msg.Links, ShouldHaveLength, 0)
			})

			Convey("Чат не найден - NotFound", func() {
				svc.EXPECT().GetLinks(mock.Anything, int64(999)).
					Return(nil, srverror.ErrChatNotFound)

				_, err := client.GetLinks(context.Background(), connect.NewRequest(&scrapperservice.GetLinksRequest{
					TgChatId: 999,
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeNotFound)
			})
		})

		Convey("AddLink", func() {
			Convey("Успешное добавление", func() {
				svc.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything, []string{"work"}, []string(nil)).
					Return(&domain.Link{ID: 1, URL: *githubURL, Tags: []string{"work"}}, nil)

				resp, err := client.AddLink(context.Background(), connect.NewRequest(&scrapperservice.AddLinkRequest{
					TgChatId: 1,
					Link: &scrappermodels.AddLinkRequest{
						Link: "https://github.com/user/repo",
						Tags: []string{"work"},
					},
				}))
				So(err, ShouldBeNil)
				So(resp.Msg.Link, ShouldNotBeNil)
				So(resp.Msg.Link.Url, ShouldEqual, "https://github.com/user/repo")
				So(resp.Msg.Link.Tags, ShouldResemble, []string{"work"})
			})

			Convey("Чат не найден - NotFound", func() {
				svc.EXPECT().AddLink(mock.Anything, int64(999), mock.Anything, mock.Anything, mock.Anything).
					Return(nil, srverror.ErrChatNotFound)

				_, err := client.AddLink(context.Background(), connect.NewRequest(&scrapperservice.AddLinkRequest{
					TgChatId: 999,
					Link: &scrappermodels.AddLinkRequest{
						Link: "https://github.com/user/repo",
					},
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeNotFound)
			})

			Convey("Ссылка уже существует - AlreadyExists", func() {
				svc.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything, mock.Anything, mock.Anything).
					Return(nil, srverror.ErrLinkAlreadyExists)

				_, err := client.AddLink(context.Background(), connect.NewRequest(&scrapperservice.AddLinkRequest{
					TgChatId: 1,
					Link: &scrappermodels.AddLinkRequest{
						Link: "https://github.com/user/repo",
					},
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeAlreadyExists)
			})

			Convey("Неподдерживаемый хост - InvalidArgument", func() {
				svc.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything, mock.Anything, mock.Anything).
					Return(nil, srverror.ErrHostNotSupported)

				_, err := client.AddLink(context.Background(), connect.NewRequest(&scrapperservice.AddLinkRequest{
					TgChatId: 1,
					Link: &scrappermodels.AddLinkRequest{
						Link: "https://example.com/page",
					},
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeInvalidArgument)
			})

			Convey("Некорректный URL - InvalidArgument", func() {
				_, err := client.AddLink(context.Background(), connect.NewRequest(&scrapperservice.AddLinkRequest{
					TgChatId: 1,
					Link: &scrappermodels.AddLinkRequest{
						Link: "://bad-url",
					},
				}))
				So(err, ShouldNotBeNil)
			})
		})

		Convey("RemoveLink", func() {
			Convey("Успешное удаление", func() {
				svc.EXPECT().RemoveLink(mock.Anything, int64(1), mock.Anything).
					Return(&domain.Link{ID: 1, URL: *githubURL}, nil)

				resp, err := client.RemoveLink(context.Background(), connect.NewRequest(&scrapperservice.RemoveLinkRequest{
					TgChatId: 1,
					Link: &scrappermodels.RemoveLinkRequest{
						Link: "https://github.com/user/repo",
					},
				}))
				So(err, ShouldBeNil)
				So(resp.Msg.Link, ShouldNotBeNil)
				So(resp.Msg.Link.Url, ShouldEqual, "https://github.com/user/repo")
			})

			Convey("Чат не найден - NotFound", func() {
				svc.EXPECT().RemoveLink(mock.Anything, int64(999), mock.Anything).
					Return(nil, srverror.ErrChatNotFound)

				_, err := client.RemoveLink(context.Background(), connect.NewRequest(&scrapperservice.RemoveLinkRequest{
					TgChatId: 999,
					Link: &scrappermodels.RemoveLinkRequest{
						Link: "https://github.com/user/repo",
					},
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeNotFound)
			})

			Convey("Ссылка не найдена - NotFound", func() {
				svc.EXPECT().RemoveLink(mock.Anything, int64(1), mock.Anything).
					Return(nil, srverror.ErrLinkNotFound)

				_, err := client.RemoveLink(context.Background(), connect.NewRequest(&scrapperservice.RemoveLinkRequest{
					TgChatId: 1,
					Link: &scrappermodels.RemoveLinkRequest{
						Link: "https://github.com/user/repo",
					},
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeNotFound)
			})

			Convey("Неизвестная ошибка - Internal", func() {
				svc.EXPECT().RemoveLink(mock.Anything, int64(1), mock.Anything).
					Return(nil, errors.New("unexpected"))

				_, err := client.RemoveLink(context.Background(), connect.NewRequest(&scrapperservice.RemoveLinkRequest{
					TgChatId: 1,
					Link: &scrappermodels.RemoveLinkRequest{
						Link: "https://github.com/user/repo",
					},
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeInternal)
			})
		})

		Convey("domainErrorToConnect", func() {
			Convey("ErrChatAlreadyExists - AlreadyExists", func() {
				err := domainErrorToConnect(srverror.ErrChatAlreadyExists)
				So(err.Code(), ShouldEqual, connect.CodeAlreadyExists)
			})

			Convey("ErrChatNotFound - NotFound", func() {
				err := domainErrorToConnect(srverror.ErrChatNotFound)
				So(err.Code(), ShouldEqual, connect.CodeNotFound)
			})

			Convey("ErrLinkNotFound - NotFound", func() {
				err := domainErrorToConnect(srverror.ErrLinkNotFound)
				So(err.Code(), ShouldEqual, connect.CodeNotFound)
			})

			Convey("ErrLinkAlreadyExists - AlreadyExists", func() {
				err := domainErrorToConnect(srverror.ErrLinkAlreadyExists)
				So(err.Code(), ShouldEqual, connect.CodeAlreadyExists)
			})

			Convey("ErrHostNotSupported - InvalidArgument", func() {
				err := domainErrorToConnect(srverror.ErrHostNotSupported)
				So(err.Code(), ShouldEqual, connect.CodeInvalidArgument)
			})

			Convey("Неизвестная ошибка - Internal", func() {
				err := domainErrorToConnect(errors.New("unknown"))
				So(err.Code(), ShouldEqual, connect.CodeInternal)
			})
		})

		Convey("New", func() {
			Convey("Создание сервера с конфигурацией", func() {
				srv, err := New(config.ServerConfig{Host: "0.0.0.0", Port: "9092"}, logger.NewNOPSlog(), svc)
				So(err, ShouldBeNil)
				So(srv, ShouldNotBeNil)
				So(srv.Addr, ShouldEqual, "0.0.0.0:9092")
			})
		})
	})
}
