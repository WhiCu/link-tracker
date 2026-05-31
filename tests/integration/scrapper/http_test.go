package scrapper

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/mock"
	"go.uber.org/fx"

	scrapperclientstorage "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/client/storage"
	scrapperserverhttp "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/http"
	scrapperservice "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/cache"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	inmemory "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/in-memory"
	pkgclient "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client"
)

const defaultLinkURL = "https://github.com/test/repo"

type testLifecycle struct {
	hooks []fx.Hook
}

func (l *testLifecycle) Append(h fx.Hook) {
	l.hooks = append(l.hooks, h)
}

func (l *testLifecycle) start(ctx context.Context) error {
	for _, h := range l.hooks {
		if h.OnStart != nil {
			if err := h.OnStart(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

func (l *testLifecycle) stop(ctx context.Context) error {
	for i := len(l.hooks) - 1; i >= 0; i-- {
		if l.hooks[i].OnStop != nil {
			if err := l.hooks[i].OnStop(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

type updateRecorder struct {
	mu      sync.Mutex
	updates []domain.RawLinkUpdate
}

func (r *updateRecorder) SendUpdate(_ context.Context, update domain.RawLinkUpdate) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updates = append(r.updates, update)
	return nil
}

type scrapperTestEnv struct {
	server *httptest.Server
	client *http.Client
}

func setupScrapperHTTP(t *testing.T) *scrapperTestEnv {
	t.Helper()
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}))

	storage := inmemory.NewStorage(log.WithGroup("storage"))
	storageWrapper := scrapperclientstorage.NewStorage(log.WithGroup("storage-wrapper"), storage, nil)
	recorder := &updateRecorder{}

	mockChecker := mocks.NewLinkChecker(t)
	mockChecker.On("CheckForUpdates", mock.Anything, mock.Anything, mock.Anything).
		Return(&pkgclient.CheckResult{Updated: false}, nil).Maybe()

	// 1. Выносим общую конфигурацию сервера с рабочим рэйт-лимитером
	serverCfg := config.ServerConfig{
		Host: "127.0.0.1",
		Resistant: config.ServerResistantConfig{
			RateLimit: config.RateLimitConfig{
				NumCounters: 1,
				Burst:       1,
				RPS:         1,
				MaxCost:     1,
				BufferItems: 1,
			},
		},
	}

	lc := &testLifecycle{}
	svc, err := scrapperservice.New(
		t.Context(),
		config.ScrapperServiceConfig{
			Scheduler: config.SchedulerConfig{Interval: time.Hour, ClientTimeout: 10 * time.Second},
			Server:    serverCfg, // 2. Передаем её в сервис
		},
		log.WithGroup("scrapper-service"), lc,
		recorder, scrapperservice.NewSimpleUpdateStrategy(recorder, storageWrapper),
		storageWrapper, cache.NopLinksCache{}, storageWrapper, mockChecker,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	// 3. Передаем ТУ ЖЕ конфигурацию в HTTP-сервер
	srv, err := scrapperserverhttp.New(
		serverCfg, log.WithGroup("scrapper-server"), svc,
	)
	if err != nil {
		t.Fatal(err)
	}

	if startErr := lc.start(t.Context()); startErr != nil {
		t.Fatal(startErr)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		_ = lc.stop(ctx)
	})

	ts := httptest.NewServer(srv.Handler)
	t.Cleanup(ts.Close)

	return &scrapperTestEnv{
		server: ts,
		client: ts.Client(),
	}
}

const defaultChatID int64 = 1

func registerChat(env *scrapperTestEnv) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/tg-chat/%d", env.server.URL, defaultChatID), nil)
	if err != nil {
		return nil, err
	}
	return env.client.Do(req)
}

func deleteChat(env *scrapperTestEnv, chatID int64) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/tg-chat/%d", env.server.URL, chatID), nil)
	if err != nil {
		return nil, err
	}
	return env.client.Do(req)
}

func addLink(env *scrapperTestEnv, chatID int64) (*http.Response, error) {
	body := fmt.Sprintf(`{"link":"%s"}`, defaultLinkURL)
	req, err := http.NewRequest(http.MethodPost, env.server.URL+"/links", bytes.NewBufferString(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Tg-Chat-Id", strconv.FormatInt(chatID, 10))
	return env.client.Do(req)
}

func getLinks(env *scrapperTestEnv, chatID int64) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, env.server.URL+"/links", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Tg-Chat-Id", strconv.FormatInt(chatID, 10))
	return env.client.Do(req)
}

func deleteLink(env *scrapperTestEnv, chatID int64, link string) (*http.Response, error) {
	body := fmt.Sprintf(`{"link":"%s"}`, link)
	req, err := http.NewRequest(http.MethodDelete, env.server.URL+"/links", bytes.NewBufferString(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Tg-Chat-Id", strconv.FormatInt(chatID, 10))
	return env.client.Do(req)
}

type linkResponse struct {
	ID   int64    `json:"id"`
	URL  string   `json:"url"`
	Tags []string `json:"tags"`
}

type listLinksResponse struct {
	Links []linkResponse `json:"links"`
	Size  int32          `json:"size"`
}

func parseListLinks(body io.Reader) (listLinksResponse, error) {
	data, err := io.ReadAll(body)
	if err != nil {
		return listLinksResponse{}, err
	}
	var result listLinksResponse
	err = json.Unmarshal(data, &result)
	return result, err
}

func containsLink(links []linkResponse, url string) bool {
	for _, l := range links {
		if l.URL == url {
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
func TestScrapperAddAndGetLink(t *testing.T) {
	env := setupScrapperHTTP(t)
	const chatID int64 = 1

	Convey("Тест 3.1: Добавление и получение ссылки", t, func() {

		Convey("POST /tg-chat/1 - регистрация чата", func() {
			resp, err := registerChat(env)
			So(err, ShouldBeNil)
			resp.Body.Close()
			So(resp.StatusCode, ShouldEqual, http.StatusOK)

			Convey("POST /links - добавление ссылки с chatId: 1", func() {
				addResp, addErr := addLink(env, chatID)
				So(addErr, ShouldBeNil)
				addResp.Body.Close()
				So(addResp.StatusCode, ShouldEqual, http.StatusOK)

				Convey("GET /links - получение ссылок", func() {
					linksResp, getErr := getLinks(env, chatID)
					So(getErr, ShouldBeNil)
					defer linksResp.Body.Close()
					So(linksResp.StatusCode, ShouldEqual, http.StatusOK)

					Convey("Список содержит добавленную ссылку", func() {
						list, parseErr := parseListLinks(linksResp.Body)
						So(parseErr, ShouldBeNil)
						So(containsLink(list.Links, defaultLinkURL), ShouldBeTrue)
					})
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
func TestScrapperAddAndDeleteLink(t *testing.T) {
	env := setupScrapperHTTP(t)

	Convey("Тест 3.2: Добавление и удаление ссылки", t, func() {

		Convey("POST /tg-chat/1 - регистрация чата", func() {
			resp, err := registerChat(env)
			So(err, ShouldBeNil)
			resp.Body.Close()
			So(resp.StatusCode, ShouldEqual, http.StatusOK)

			Convey("POST /links - добавление ссылки", func() {
				addResp, addErr := addLink(env, defaultChatID)
				So(addErr, ShouldBeNil)
				addResp.Body.Close()
				So(addResp.StatusCode, ShouldEqual, http.StatusOK)

				Convey("DELETE /links - удаление ссылки", func() {
					deleteResp, deleteErr := deleteLink(env, defaultChatID, defaultLinkURL)
					So(deleteErr, ShouldBeNil)
					deleteResp.Body.Close()
					So(deleteResp.StatusCode, ShouldEqual, http.StatusOK)

					Convey("GET /links - список без удалённой ссылки", func() {
						linksResp, getErr := getLinks(env, defaultChatID)
						So(getErr, ShouldBeNil)
						defer linksResp.Body.Close()
						So(linksResp.StatusCode, ShouldEqual, http.StatusOK)

						list, parseErr := parseListLinks(linksResp.Body)
						So(parseErr, ShouldBeNil)
						So(containsLink(list.Links, defaultLinkURL), ShouldBeFalse)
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
func TestScrapperDeleteLinkFromNonExistentChat(t *testing.T) {
	env := setupScrapperHTTP(t)
	const otherChatID int64 = 999
	const linkURL = "https://github.com/test/repo"

	Convey("Тест 3.3: Попытка удаления ссылки из несуществующего чата", t, func() {

		Convey("POST /tg-chat/1 - регистрация чата", func() {
			resp, err := registerChat(env)
			So(err, ShouldBeNil)
			resp.Body.Close()
			So(resp.StatusCode, ShouldEqual, http.StatusOK)

			Convey("POST /links - добавление ссылки в чат 1", func() {
				addResp, addErr := addLink(env, defaultChatID)
				So(addErr, ShouldBeNil)
				addResp.Body.Close()
				So(addResp.StatusCode, ShouldEqual, http.StatusOK)

				Convey("DELETE /links с chatId: 999 - ответ не 200", func() {
					deleteResp, deleteErr := deleteLink(env, otherChatID, linkURL)
					So(deleteErr, ShouldBeNil)
					deleteResp.Body.Close()
					So(deleteResp.StatusCode, ShouldNotEqual, http.StatusOK)

					Convey("GET /links - ссылка всё ещё присутствует", func() {
						linksResp, getErr := getLinks(env, defaultChatID)
						So(getErr, ShouldBeNil)
						defer linksResp.Body.Close()
						So(linksResp.StatusCode, ShouldEqual, http.StatusOK)

						list, parseErr := parseListLinks(linksResp.Body)
						So(parseErr, ShouldBeNil)
						So(containsLink(list.Links, linkURL), ShouldBeTrue)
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
func TestScrapperAddLinkToNonExistentChat(t *testing.T) {
	env := setupScrapperHTTP(t)
	const otherChatID int64 = 2

	Convey("Тест 3.4: Добавление ссылки в несуществующий чат", t, func() {

		Convey("POST /tg-chat/1 - регистрация чата 1", func() {
			resp, err := registerChat(env)
			So(err, ShouldBeNil)
			resp.Body.Close()
			So(resp.StatusCode, ShouldEqual, http.StatusOK)

			Convey("POST /links с chatId: 2 - ошибка", func() {
				addResp, addErr := addLink(env, otherChatID)
				So(addErr, ShouldBeNil)
				addResp.Body.Close()
				So(addResp.StatusCode, ShouldNotEqual, http.StatusOK)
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
func TestScrapperWorkWithDeletedChat(t *testing.T) {
	env := setupScrapperHTTP(t)
	const chatID int64 = 1

	Convey("Тест 3.5: Работа с удалённым чатом", t, func() {

		Convey("POST /tg-chat/1 - регистрация чата", func() {
			resp, err := registerChat(env)
			So(err, ShouldBeNil)
			resp.Body.Close()
			So(resp.StatusCode, ShouldEqual, http.StatusOK)

			Convey("DELETE /tg-chat/1 - удаление чата", func() {
				deleteResp, deleteErr := deleteChat(env, chatID)
				So(deleteErr, ShouldBeNil)
				deleteResp.Body.Close()
				So(deleteResp.StatusCode, ShouldEqual, http.StatusOK)

				Convey("POST /links с chatId: 1 - ответ не 200", func() {
					addResp, addErr := addLink(env, chatID)
					So(addErr, ShouldBeNil)
					addResp.Body.Close()
					So(addResp.StatusCode, ShouldNotEqual, http.StatusOK)
				})
			})
		})
	})
}

// 3.6 Удаление несуществующего чата
// Отправьте DELETE-запрос /tg-chat/1, если чат ещё не был зарегистрирован.
// → Ожидается: 404 Not Found
func TestScrapperDeleteNonExistentChat(t *testing.T) {
	env := setupScrapperHTTP(t)
	const chatID int64 = 1

	Convey("Тест 3.6: Удаление несуществующего чата", t, func() {

		Convey("DELETE /tg-chat/1 без регистрации - ответ 404 Not Found", func() {
			resp, err := deleteChat(env, chatID)
			So(err, ShouldBeNil)
			resp.Body.Close()
			So(resp.StatusCode, ShouldEqual, http.StatusNotFound)
		})
	})
}
