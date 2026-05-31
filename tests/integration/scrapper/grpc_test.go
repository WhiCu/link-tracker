package scrapper

import (
	"context"
	"errors"
	"log/slog"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	connect "connectrpc.com/connect"
	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/mock"

	scrappermodels "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/models"
	scrapperv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/service"
	scrapperconnect "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/service/v1serviceconnect"
	scrapperclientstorage "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/storage"
	scrapperservergrpc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/grpc"
	scrapperservice "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/cache"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	inmemory "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/in-memory"
	pkgclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client"
)

type grpcScrapperTestEnv struct {
	client scrapperconnect.ScrapperServiceClient
}

func setupScrapperGRPC(t *testing.T) *grpcScrapperTestEnv {
	t.Helper()
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}))

	storage := inmemory.NewStorage(log.WithGroup("storage"))
	storageWrapper := scrapperclientstorage.NewStorage(log.WithGroup("storage-wrapper"), storage, nil)
	recorder := &updateRecorder{}

	mockChecker := mocks.NewLinkChecker(t)
	mockChecker.EXPECT().CheckForUpdates(mock.Anything, mock.Anything, mock.Anything).
		Return(&pkgclient.CheckResult{Updated: false}, nil).Maybe()

	lc := &testLifecycle{}
	svc, err := scrapperservice.New(
		t.Context(),
		config.ScrapperServiceConfig{
			Scheduler: config.SchedulerConfig{Interval: time.Hour, ClientTimeout: 10 * time.Second},
		},
		log.WithGroup("scrapper-service"), lc,
		recorder, scrapperservice.NewSimpleUpdateStrategy(recorder, storageWrapper),
		storageWrapper, cache.NopLinksCache{}, storageWrapper, mockChecker,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	srv, err := scrapperservergrpc.New(
		config.ServerConfig{Host: "127.0.0.1"}, log.WithGroup("scrapper-server"), svc, nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	if startErr := lc.start(t.Context()); startErr != nil {
		t.Fatal(startErr)
	}
	t.Cleanup(func() {
		stopCtx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		_ = lc.stop(stopCtx)
	})

	ts := httptest.NewUnstartedServer(srv.Handler)
	ts.EnableHTTP2 = true
	ts.StartTLS()
	t.Cleanup(ts.Close)

	client := scrapperconnect.NewScrapperServiceClient(ts.Client(), ts.URL, connect.WithGRPC())

	return &grpcScrapperTestEnv{client: client}
}

func requireConnectCode(err error) connect.Code {
	var connectErr *connect.Error
	if errors.As(err, &connectErr) {
		return connectErr.Code()
	}
	return 0
}

func containsLinkGRPC(links []*scrappermodels.LinkResponse, url string) bool {
	for _, l := range links {
		if l.GetUrl() == url {
			return true
		}
	}
	return false
}

// 3.1 Добавление и получение ссылки
// Отправьте POST-запрос /tg-chat/1 для регистрации Telegram-чата.
// → Ожидается: 200 OK
// Отправьте POST-запрос /links с валидным телом, содержащим ссылку и chatId: 1.
// → Ожидается: 200 OK
// Отправьте GET-запрос /links.
// → Ожидается: 200 OK, в ответе — список ссылок, содержащий добавленную ранее.
func TestGRPCScrapperAddAndGetLink(t *testing.T) {
	env := setupScrapperGRPC(t)
	ctx := t.Context()
	var chatID int64 = 1
	const linkURL = "https://github.com/test/repo"

	Convey("Тест 3.1: Добавление и получение ссылки", t, func() {

		Convey("RegisterChat - регистрация чата", func() {
			_, err := env.client.RegisterChat(ctx, connect.NewRequest(&scrapperv1.RegisterChatRequest{Id: chatID}))
			So(err, ShouldBeNil)

			Convey("AddLink - добавление ссылки", func() {
				_, addErr := env.client.AddLink(ctx, connect.NewRequest(&scrapperv1.AddLinkRequest{
					TgChatId: chatID,
					Link:     &scrappermodels.AddLinkRequest{Link: linkURL},
				}))
				So(addErr, ShouldBeNil)

				Convey("GetLinks - ссылка присутствует в списке", func() {
					linksResp, getErr := env.client.GetLinks(ctx, connect.NewRequest(&scrapperv1.GetLinksRequest{TgChatId: chatID}))
					So(getErr, ShouldBeNil)
					So(containsLinkGRPC(linksResp.Msg.GetLinks(), linkURL), ShouldBeTrue)
				})
			})
		})
	})
}

// 3.2 Добавление и удаление ссылки
// Отправьте POST-запрос /tg-chat/1 для регистрации чата.
// → Ожидается: 200 OK
// Отправьте POST-запрос /links с chatId: 1.
// → Ожидается: 200 OK
// Отправьте DELETE-запрос /links с телом, содержащим ссылку и chatId: 1.
// → Ожидается: 200 OK
// Отправьте GET-запрос  /links.
// → Ожидается: 200 OK, в ответе — список ссылок без удалённой.
func TestGRPCScrapperAddAndDeleteLink(t *testing.T) {
	env := setupScrapperGRPC(t)
	ctx := t.Context()
	var chatID int64 = 1
	const linkURL = "https://github.com/test/repo"

	Convey("Тест 3.2: Добавление и удаление ссылки", t, func() {

		Convey("RegisterChat - регистрация чата", func() {
			_, err := env.client.RegisterChat(ctx, connect.NewRequest(&scrapperv1.RegisterChatRequest{Id: chatID}))
			So(err, ShouldBeNil)

			Convey("AddLink - добавление ссылки", func() {
				_, addErr := env.client.AddLink(ctx, connect.NewRequest(&scrapperv1.AddLinkRequest{
					TgChatId: chatID,
					Link:     &scrappermodels.AddLinkRequest{Link: linkURL},
				}))
				So(addErr, ShouldBeNil)

				Convey("RemoveLink - удаление ссылки", func() {
					_, removeErr := env.client.RemoveLink(ctx, connect.NewRequest(&scrapperv1.RemoveLinkRequest{
						TgChatId: chatID,
						Link:     &scrappermodels.RemoveLinkRequest{Link: linkURL},
					}))
					So(removeErr, ShouldBeNil)

					Convey("GetLinks - список без удалённой ссылки", func() {
						linksResp, getErr := env.client.GetLinks(ctx, connect.NewRequest(&scrapperv1.GetLinksRequest{TgChatId: chatID}))
						So(getErr, ShouldBeNil)
						So(containsLinkGRPC(linksResp.Msg.GetLinks(), linkURL), ShouldBeFalse)
					})
				})
			})
		})
	})
}

// 3.3 Попытка удаления ссылки из несуществующего чата
// Отправьте POST-запрос /tg-chat/1 для регистрации чата.
// → Ожидается: 200 OK
// Отправьте POST-запрос /links с chatId: 1.
// → Ожидается: 200 OK
// Отправьте DELETE-запрос /links с chatId, которого нет в системе (например, chatId: 999).
// → Ожидается: не 200 OK (например, 404 или 400)
// Отправьте GET-запрос /links.
// → Ожидается: 200 OK, в ответе — список всё ещё содержит ранее добавленную ссылку.
func TestGRPCScrapperDeleteLinkFromNonExistentChat(t *testing.T) {
	env := setupScrapperGRPC(t)
	ctx := t.Context()
	var chatID int64 = 1
	var otherChatID int64 = 999
	const linkURL = "https://github.com/test/repo"

	Convey("Тест 3.3: Попытка удаления ссылки из несуществующего чата", t, func() {

		Convey("RegisterChat - регистрация чата 1", func() {
			_, err := env.client.RegisterChat(ctx, connect.NewRequest(&scrapperv1.RegisterChatRequest{Id: chatID}))
			So(err, ShouldBeNil)

			Convey("AddLink - добавление ссылки в чат 1", func() {
				_, addErr := env.client.AddLink(ctx, connect.NewRequest(&scrapperv1.AddLinkRequest{
					TgChatId: chatID,
					Link:     &scrappermodels.AddLinkRequest{Link: linkURL},
				}))
				So(addErr, ShouldBeNil)

				Convey("RemoveLink с chatId: 999 - ошибка NotFound", func() {
					_, removeErr := env.client.RemoveLink(ctx, connect.NewRequest(&scrapperv1.RemoveLinkRequest{
						TgChatId: otherChatID,
						Link:     &scrappermodels.RemoveLinkRequest{Link: linkURL},
					}))
					So(removeErr, ShouldNotBeNil)
					So(requireConnectCode(removeErr), ShouldEqual, connect.CodeNotFound)

					Convey("GetLinks - ссылка всё ещё присутствует", func() {
						linksResp, getErr := env.client.GetLinks(ctx, connect.NewRequest(&scrapperv1.GetLinksRequest{TgChatId: chatID}))
						So(getErr, ShouldBeNil)
						So(containsLinkGRPC(linksResp.Msg.GetLinks(), linkURL), ShouldBeTrue)
					})
				})
			})
		})
	})
}

// 3.4 Добавление ссылки в несуществующий чат
// Отправьте POST-запрос /tg-chat/1 для регистрации чата.
// → Ожидается: 200 OK
// Отправьте POST-запрос /links с chatId, которого нет в системе (например, chatId: 2).
// → Ожидается: не 200 OK
func TestGRPCScrapperAddLinkToNonExistentChat(t *testing.T) {
	env := setupScrapperGRPC(t)
	ctx := t.Context()
	var chatID int64 = 1
	var otherChatID int64 = 2
	const linkURL = "https://github.com/test/repo"

	Convey("Тест 3.4: Добавление ссылки в несуществующий чат", t, func() {

		Convey("RegisterChat - регистрация чата 1", func() {
			_, err := env.client.RegisterChat(ctx, connect.NewRequest(&scrapperv1.RegisterChatRequest{Id: chatID}))
			So(err, ShouldBeNil)

			Convey("AddLink с chatId: 2 - ошибка", func() {
				_, addErr := env.client.AddLink(ctx, connect.NewRequest(&scrapperv1.AddLinkRequest{
					TgChatId: otherChatID,
					Link:     &scrappermodels.AddLinkRequest{Link: linkURL},
				}))
				So(addErr, ShouldNotBeNil)
				So(requireConnectCode(addErr), ShouldEqual, connect.CodeNotFound)
			})
		})
	})
}

// 3.5 Работа с удалённым чатом
// Отправьте POST-запрос /tg-chat/1 для регистрации чата.
// → Ожидается: 200 OK
// Отправьте DELETE-запрос /tg-chat/1 для удаления чата.
// → Ожидается: 200 OK
// Попробуйте отправить POST-запрос /links с chatId: 1.
// → Ожидается: не 200 OK
func TestGRPCScrapperWorkWithDeletedChat(t *testing.T) {
	env := setupScrapperGRPC(t)
	ctx := t.Context()
	var chatID int64 = 1
	const linkURL = "https://github.com/test/repo"

	Convey("Тест 3.5: Работа с удалённым чатом", t, func() {

		Convey("RegisterChat - регистрация чата", func() {
			_, err := env.client.RegisterChat(ctx, connect.NewRequest(&scrapperv1.RegisterChatRequest{Id: chatID}))
			So(err, ShouldBeNil)

			Convey("DeleteChat - удаление чата", func() {
				_, deleteErr := env.client.DeleteChat(ctx, connect.NewRequest(&scrapperv1.DeleteChatRequest{Id: chatID}))
				So(deleteErr, ShouldBeNil)

				Convey("AddLink с chatId: 1 - ошибка NotFound", func() {
					_, addErr := env.client.AddLink(ctx, connect.NewRequest(&scrapperv1.AddLinkRequest{
						TgChatId: chatID,
						Link:     &scrappermodels.AddLinkRequest{Link: linkURL},
					}))
					So(addErr, ShouldNotBeNil)
					So(requireConnectCode(addErr), ShouldEqual, connect.CodeNotFound)
				})
			})
		})
	})
}

// 3.6 Удаление несуществующего чата
// Отправьте DELETE-запрос /tg-chat/1, если чат ещё не был зарегистрирован.
// → Ожидается: 404 Not Found
func TestGRPCScrapperDeleteNonExistentChat(t *testing.T) {
	env := setupScrapperGRPC(t)
	ctx := t.Context()
	var chatID int64 = 1

	Convey("Тест 3.6: Удаление несуществующего чата", t, func() {

		Convey("DeleteChat без регистрации - ошибка NotFound", func() {
			_, err := env.client.DeleteChat(ctx, connect.NewRequest(&scrapperv1.DeleteChatRequest{Id: chatID}))
			So(err, ShouldNotBeNil)
			So(requireConnectCode(err), ShouldEqual, connect.CodeNotFound)
		})
	})
}
