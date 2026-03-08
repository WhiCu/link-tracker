package server

import (
	"context"
	"errors"
	"net/http/httptest"
	"net/url"
	"testing"

	connect "connectrpc.com/connect"
	botmodels "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/models"
	botservice "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/service/v1serviceconnect"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/grpc/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/mock"
)

func newGRPCTestServer(t *testing.T, svc Service) (*httptest.Server, v1serviceconnect.BotServiceClient) {
	t.Helper()
	srv, err := New(config.ServerConfig{}, logger.NewNOPSlog(), svc)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewUnstartedServer(srv.Handler)
	ts.EnableHTTP2 = true
	ts.StartTLS()

	client := v1serviceconnect.NewBotServiceClient(ts.Client(), ts.URL)
	return ts, client
}

func TestBotGRPCServer(t *testing.T) {
	Convey("Bot gRPC Server", t, func() {
		svc := mocks.NewService(t)
		server, client := newGRPCTestServer(t, svc)
		defer server.Close()

		Convey("SendUpdate", func() {
			Convey("Успешная отправка обновления", func() {
				svc.EXPECT().SendUpdate(mock.Anything, mock.Anything).Return(nil)

				resp, err := client.SendUpdate(context.Background(), connect.NewRequest(&botservice.SendUpdateRequest{
					Update: &botmodels.LinkUpdate{
						Id:          1,
						Url:         "https://github.com/user/repo",
						Description: "New commit",
						TgChatIds:   []int64{1, 2},
					},
				}))
				So(err, ShouldBeNil)
				So(resp, ShouldNotBeNil)
			})

			Convey("Ошибка сервиса - connect.CodeInternal", func() {
				svc.EXPECT().SendUpdate(mock.Anything, mock.Anything).Return(errors.New("service failure"))

				_, err := client.SendUpdate(context.Background(), connect.NewRequest(&botservice.SendUpdateRequest{
					Update: &botmodels.LinkUpdate{
						Id:          1,
						Url:         "https://github.com/user/repo",
						Description: "update",
						TgChatIds:   []int64{1},
					},
				}))
				So(err, ShouldNotBeNil)
				So(connect.CodeOf(err), ShouldEqual, connect.CodeInternal)
			})

			Convey("Конвертация protoLinkUpdateToDomain сохраняет поля", func() {
				var captured domain.LinkUpdate
				svc.EXPECT().SendUpdate(mock.Anything, mock.Anything).
					RunAndReturn(func(_ context.Context, upd domain.LinkUpdate) error {
						captured = upd
						return nil
					})

				_, err := client.SendUpdate(context.Background(), connect.NewRequest(&botservice.SendUpdateRequest{
					Update: &botmodels.LinkUpdate{
						Id:          42,
						Url:         "https://github.com/user/repo",
						Description: "test desc",
						TgChatIds:   []int64{10, 20},
					},
				}))
				So(err, ShouldBeNil)
				So(captured.ID, ShouldEqual, 42)
				So(captured.Description, ShouldEqual, "test desc")
				So(captured.TgChatIDs, ShouldResemble, []int64{10, 20})
				So(captured.URL.String(), ShouldEqual, "https://github.com/user/repo")
			})

			Convey("Пустой URL - валидация protobufs (url обязателен)", func() {
				_, err := client.SendUpdate(context.Background(), connect.NewRequest(&botservice.SendUpdateRequest{
					Update: &botmodels.LinkUpdate{
						Id: 1,
					},
				}))
				So(err, ShouldNotBeNil)
			})
		})

		Convey("New", func() {
			Convey("Создание сервера с валидной конфигурацией", func() {
				srv, err := New(config.ServerConfig{Host: "0.0.0.0", Port: "9090"}, logger.NewNOPSlog(), svc)
				So(err, ShouldBeNil)
				So(srv, ShouldNotBeNil)
				So(srv.Addr, ShouldEqual, "0.0.0.0:9090")
			})
		})

		Convey("protoLinkUpdateToDomain", func() {
			Convey("Корректное преобразование", func() {
				update := &botmodels.LinkUpdate{
					Id:          5,
					Url:         "https://github.com/test/repo",
					Description: "hello",
					TgChatIds:   []int64{100},
				}
				result := protoLinkUpdateToDomain(update)
				So(result.ID, ShouldEqual, 5)
				So(result.Description, ShouldEqual, "hello")
				So(result.TgChatIDs, ShouldResemble, []int64{100})
				So(result.URL.String(), ShouldEqual, "https://github.com/test/repo")
			})

			Convey("Пустой URL - не паникует", func() {
				update := &botmodels.LinkUpdate{Id: 1}
				result := protoLinkUpdateToDomain(update)
				So(result.ID, ShouldEqual, 1)
				So(result.URL, ShouldResemble, url.URL{})
			})
		})
	})
}
