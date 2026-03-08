package bot

import (
	"context"
	"errors"
	"log/slog"
	"net/http/httptest"
	"os"
	"testing"

	connect "connectrpc.com/connect"
	. "github.com/smartystreets/goconvey/convey"

	botmodels "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/models"
	botv1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/service"
	botconnect "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/service/v1serviceconnect"
	botservergrpc "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/grpc"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type grpcBotTestEnv struct {
	botClient botconnect.BotServiceClient
	recorder  *updateRecorder
}

func setupBotGRPC(t *testing.T) *grpcBotTestEnv {
	t.Helper()
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}))
	recorder := &updateRecorder{}

	srv, err := botservergrpc.New(config.ServerConfig{Host: "127.0.0.1"}, log, recorder)
	if err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewUnstartedServer(srv.Handler)
	ts.EnableHTTP2 = true
	ts.StartTLS()
	t.Cleanup(ts.Close)

	botClient := botconnect.NewBotServiceClient(ts.Client(), ts.URL, connect.WithGRPC())

	return &grpcBotTestEnv{
		botClient: botClient,
		recorder:  recorder,
	}
}

// Тест 1: Корректный запрос к сервису Бота
// Отправьте POST-запрос /updates в сервис Бота с телом, соответствующим ожидаемой схеме.
// Убедитесь, что ответ - 200 OK.
func TestGRPCBotSendUpdate_ValidRequest(t *testing.T) {
	env := setupBotGRPC(t)
	ctx := context.Background()

	Convey("Тест 1: Корректный запрос к сервису Бота", t, func() {
		_, err := env.botClient.SendUpdate(ctx, connect.NewRequest(&botv1.SendUpdateRequest{
			Update: &botmodels.LinkUpdate{
				Id:          1,
				Url:         "https://github.com/test/repo",
				Description: "new commit pushed",
				TgChatIds:   []int64{100, 200},
			},
		}))

		Convey("Ответ - 200 OK и обновление доставлено в сервис бота", func() {
			So(err, ShouldBeNil)

			updates := env.recorder.getUpdates()
			So(updates, ShouldHaveLength, 1)
			So(updates[0].ID, ShouldEqual, 1)
			So(updates[0].URL.String(), ShouldEqual, "https://github.com/test/repo")
			So(updates[0].Description, ShouldEqual, "new commit pushed")
			So(updates[0].TgChatIDs, ShouldResemble, []int64{100, 200})
		})
	})
}

// Тест 2: Некорректный запрос к сервису Бота
// Отправьте POST-запрос /updates в сервис Бота с телом, не соответствующим ожидаемой схеме (например, с отсутствующими или неверными полями).
// Убедитесь, что ответ — не 200 OK (например, 400 Bad Request).
func TestGRPCBotSendUpdate_InvalidRequest(t *testing.T) {
	env := setupBotGRPC(t)
	ctx := context.Background()

	Convey("Тест 2: Некорректный запрос к сервису Бота", t, func() {

		Convey("При отправке запроса с невалидным URL", func() {
			_, err := env.botClient.SendUpdate(ctx, connect.NewRequest(&botv1.SendUpdateRequest{
				Update: &botmodels.LinkUpdate{
					Id:          1,
					Url:         "",
					Description: "test",
					TgChatIds:   []int64{1},
				},
			}))

			Convey("Сервер возвращает connect-ошибку", func() {
				var connectErr *connect.Error
				So(errors.As(err, &connectErr), ShouldBeTrue)
			})
		})
	})
}
