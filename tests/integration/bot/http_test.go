package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	botserverhttp "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type updateRecorder struct {
	mu      sync.Mutex
	updates []domain.ProcessedLinkUpdate
}

func (r *updateRecorder) SendUpdate(_ context.Context, update domain.ProcessedLinkUpdate) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updates = append(r.updates, update)
	return nil
}

func (r *updateRecorder) getUpdates() []domain.ProcessedLinkUpdate {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]domain.ProcessedLinkUpdate, len(r.updates))
	copy(result, r.updates)
	return result
}

type botTestEnv struct {
	server   *httptest.Server
	client   *http.Client
	recorder *updateRecorder
}

func setupBotHTTP(t *testing.T) *botTestEnv {
	t.Helper()
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}))
	recorder := &updateRecorder{}
	srv, err := botserverhttp.New(config.ServerConfig{Host: "127.0.0.1"}, log, recorder)
	if err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(srv.Handler)
	t.Cleanup(ts.Close)

	return &botTestEnv{
		server:   ts,
		client:   ts.Client(),
		recorder: recorder,
	}
}

// Тест 1: Корректный запрос к сервису Бота
// Отправьте POST-запрос /updates в сервис Бота с телом, соответствующим ожидаемой схеме.
// Убедитесь, что ответ - 200 OK.
func TestBotUpdatesPost_ValidRequest(t *testing.T) {
	env := setupBotHTTP(t)

	Convey("Тест 1: Корректный запрос к сервису Бота", t, func() {
		body := `{"id":1,"url":"https://github.com/test/repo","description":"new commit pushed","tgChatIds":[100,200]}`
		resp, err := env.client.Post(
			env.server.URL+"/updates",
			"application/json",
			bytes.NewBufferString(body),
		)
		So(err, ShouldBeNil)
		defer resp.Body.Close()

		Convey("Ответ - 200 OK и обновление доставлено в сервис бота", func() {
			So(resp.StatusCode, ShouldEqual, http.StatusOK)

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
// POST /updates с невалидным телом → не 200 OK (400 Bad Request).
func TestBotUpdatesPost_InvalidRequest(t *testing.T) {
	env := setupBotHTTP(t)

	Convey("Тест 2: Некорректный запрос к сервису Бота", t, func() {

		Convey("При отправке неправильного JSON", func() {
			resp, err := env.client.Post(
				env.server.URL+"/updates",
				"application/json",
				bytes.NewBufferString(`{invalid json`),
			)
			So(err, ShouldBeNil)
			defer resp.Body.Close()

			Convey("Ответ - не 200 OK", func() {
				So(resp.StatusCode, ShouldNotEqual, http.StatusOK)
			})

			Convey("Тело ответа - валидный JSON с описанием ошибки", func() {
				respBody, readErr := io.ReadAll(resp.Body)
				So(readErr, ShouldBeNil)

				var errResp map[string]any
				err = json.Unmarshal(respBody, &errResp)
				So(err, ShouldBeNil)
			})
		})

		Convey("При отправке неверного типа поля (id - строка вместо числа)", func() {
			resp, err := env.client.Post(
				env.server.URL+"/updates",
				"application/json",
				bytes.NewBufferString(`{"id":"not-a-number"}`),
			)
			So(err, ShouldBeNil)
			defer resp.Body.Close()

			Convey("Ответ - не 200 OK", func() {
				So(resp.StatusCode, ShouldNotEqual, http.StatusOK)
			})
		})
	})
}
