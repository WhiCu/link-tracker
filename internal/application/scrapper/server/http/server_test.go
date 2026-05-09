package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/mock"

	"github.com/whicu-modules/logger"
	srverror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/http/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

func newTestServer(t *testing.T, svc *mocks.Service) *httptest.Server {
	t.Helper()
	return newTestServerWithCfg(t, svc, config.ServerConfig{
		Resistant: config.ServerResistantConfig{
			RateLimit: config.RateLimitConfig{
				RPS:         1000,
				Burst:       1000,
				TTL:         time.Minute,
				NumCounters: 1000,
				MaxCost:     1000,
				BufferItems: 64,
			},
		},
	})
}

func newTestServerWithCfg(t *testing.T, svc *mocks.Service, cfg config.ServerConfig) *httptest.Server {
	t.Helper()
	srv, err := New(cfg, logger.NewNOPSlog(), svc)
	if err != nil {
		t.Fatal(err)
	}
	return httptest.NewServer(srv.Handler)
}

func doPostChat(t *testing.T, baseURL string, chatID string) *http.Response {
	t.Helper()
	resp, err := http.Post(baseURL+"/tg-chat/"+chatID, "application/json", bytes.NewReader([]byte{}))
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func doDeleteChat(t *testing.T, baseURL string, chatID string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodDelete, baseURL+"/tg-chat/"+chatID, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func doGetLinks(t *testing.T, baseURL string, chatID string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, baseURL+"/links", nil)
	req.Header.Set("Tg-Chat-Id", chatID)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func doPostLink(t *testing.T, baseURL string, chatID string, body []byte) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, baseURL+"/links", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Tg-Chat-Id", chatID)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func doDeleteLink(t *testing.T, baseURL string, chatID string, body []byte) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodDelete, baseURL+"/links", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Tg-Chat-Id", chatID)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestScrapperHTTPServer(t *testing.T) {
	githubURL, _ := url.Parse("https://github.com/user/repo")
	ctx := t.Context()

	Convey("Scrapper HTTP Server", t, func() {
		svc := mocks.NewService(t)
		server := newTestServer(t, svc)
		t.Cleanup(server.Close)

		Convey("TgChatIDPost - регистрация чата", func() {
			Convey("Успешная регистрация", func() {
				svc.EXPECT().RegisterChat(mock.Anything, int64(1)).Return(nil)

				resp := doPostChat(t, server.URL, "1")
				So(resp.StatusCode, ShouldEqual, http.StatusOK)
				resp.Body.Close()
			})

			Convey("Чат уже существует - 409 Conflict", func() {
				svc.EXPECT().RegisterChat(mock.Anything, int64(1)).Return(srverror.ErrChatAlreadyExists)

				resp := doPostChat(t, server.URL, "1")
				So(resp.StatusCode, ShouldEqual, http.StatusConflict)
				resp.Body.Close()
			})

			Convey("Неизвестная ошибка - ogen HandleError (400)", func() {
				svc.EXPECT().RegisterChat(mock.Anything, int64(1)).Return(errors.New("unexpected"))

				resp := doPostChat(t, server.URL, "1")
				So(resp.StatusCode, ShouldEqual, http.StatusBadRequest)
				resp.Body.Close()
			})
		})

		Convey("TgChatIDDelete - удаление чата", func() {
			Convey("Успешное удаление", func() {
				svc.EXPECT().DeleteChat(mock.Anything, int64(1)).Return(nil)

				resp := doDeleteChat(t, server.URL, "1")
				So(resp.StatusCode, ShouldEqual, http.StatusOK)
				resp.Body.Close()
			})

			Convey("Чат не найден - 404", func() {
				svc.EXPECT().DeleteChat(mock.Anything, int64(1)).Return(srverror.ErrChatNotFound)

				resp := doDeleteChat(t, server.URL, "1")
				So(resp.StatusCode, ShouldEqual, http.StatusNotFound)
				resp.Body.Close()
			})

			Convey("Неизвестная ошибка - ogen HandleError (400)", func() {
				svc.EXPECT().DeleteChat(mock.Anything, int64(1)).Return(errors.New("unexpected"))

				resp := doDeleteChat(t, server.URL, "1")
				So(resp.StatusCode, ShouldEqual, http.StatusBadRequest)
				resp.Body.Close()
			})
		})

		Convey("LinksGet - получение ссылок", func() {
			Convey("Успешное получение списка ссылок", func() {
				svc.EXPECT().GetLinks(mock.Anything, int64(1)).
					Return([]domain.Link{{ID: 1, URL: *githubURL, Tags: []string{"work"}}}, nil)

				resp := doGetLinks(t, server.URL, "1")
				So(resp.StatusCode, ShouldEqual, http.StatusOK)

				var result map[string]interface{}
				json.NewDecoder(resp.Body).Decode(&result)
				resp.Body.Close()

				links, _ := result["links"].([]interface{})
				So(len(links), ShouldEqual, 1)
			})

			Convey("Пустой список ссылок", func() {
				svc.EXPECT().GetLinks(mock.Anything, int64(1)).
					Return([]domain.Link{}, nil)

				resp := doGetLinks(t, server.URL, "1")
				So(resp.StatusCode, ShouldEqual, http.StatusOK)

				var result map[string]interface{}
				json.NewDecoder(resp.Body).Decode(&result)
				resp.Body.Close()

				links, _ := result["links"].([]interface{})
				So(len(links), ShouldEqual, 0)
			})

			Convey("Чат не найден - 404", func() {
				svc.EXPECT().GetLinks(mock.Anything, int64(999)).
					Return(nil, srverror.ErrChatNotFound)

				resp := doGetLinks(t, server.URL, "999")
				So(resp.StatusCode, ShouldEqual, http.StatusNotFound)
				resp.Body.Close()
			})
		})

		Convey("LinksPost - добавление ссылки", func() {
			Convey("Успешное добавление", func() {
				svc.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything, []string{"work"}, []string(nil)).
					Return(&domain.Link{ID: 1, URL: *githubURL, Tags: []string{"work"}}, nil)

				body, _ := json.Marshal(map[string]interface{}{
					"link": "https://github.com/user/repo",
					"tags": []string{"work"},
				})
				resp := doPostLink(t, server.URL, "1", body)
				So(resp.StatusCode, ShouldEqual, http.StatusOK)

				var result map[string]interface{}
				json.NewDecoder(resp.Body).Decode(&result)
				resp.Body.Close()

				So(result["url"], ShouldEqual, "https://github.com/user/repo")
			})

			Convey("Чат не найден - 404", func() {
				svc.EXPECT().AddLink(mock.Anything, int64(999), mock.Anything, mock.Anything, mock.Anything).
					Return(nil, srverror.ErrChatNotFound)

				body, _ := json.Marshal(map[string]interface{}{
					"link": "https://github.com/user/repo",
				})
				resp := doPostLink(t, server.URL, "999", body)
				So(resp.StatusCode, ShouldEqual, http.StatusNotFound)
				resp.Body.Close()
			})

			Convey("Ссылка уже существует - 409 Conflict", func() {
				svc.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything, mock.Anything, mock.Anything).
					Return(nil, srverror.ErrLinkAlreadyExists)

				body, _ := json.Marshal(map[string]interface{}{
					"link": "https://github.com/user/repo",
				})
				resp := doPostLink(t, server.URL, "1", body)
				So(resp.StatusCode, ShouldEqual, http.StatusConflict)
				resp.Body.Close()
			})

			Convey("Неподдерживаемый хост - 400 Bad Request", func() {
				svc.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything, mock.Anything, mock.Anything).
					Return(nil, srverror.ErrHostNotSupported)

				body, _ := json.Marshal(map[string]interface{}{
					"link": "https://example.com/page",
				})
				resp := doPostLink(t, server.URL, "1", body)
				So(resp.StatusCode, ShouldEqual, http.StatusBadRequest)
				resp.Body.Close()
			})

			Convey("Неизвестная ошибка - ogen HandleError (400)", func() {
				svc.EXPECT().AddLink(mock.Anything, int64(1), mock.Anything, mock.Anything, mock.Anything).
					Return(nil, errors.New("unexpected"))

				body, _ := json.Marshal(map[string]interface{}{
					"link": "https://github.com/user/repo",
				})
				resp := doPostLink(t, server.URL, "1", body)
				So(resp.StatusCode, ShouldEqual, http.StatusBadRequest)
				resp.Body.Close()
			})
		})

		Convey("LinksDelete - удаление ссылки", func() {
			Convey("Успешное удаление", func() {
				svc.EXPECT().RemoveLink(mock.Anything, int64(1), mock.Anything).
					Return(&domain.Link{ID: 1, URL: *githubURL}, nil)

				body, _ := json.Marshal(map[string]interface{}{
					"link": "https://github.com/user/repo",
				})
				resp := doDeleteLink(t, server.URL, "1", body)
				So(resp.StatusCode, ShouldEqual, http.StatusOK)
				resp.Body.Close()
			})

			Convey("Чат не найден - 404", func() {
				svc.EXPECT().RemoveLink(mock.Anything, int64(999), mock.Anything).
					Return(nil, srverror.ErrChatNotFound)

				body, _ := json.Marshal(map[string]interface{}{
					"link": "https://github.com/user/repo",
				})
				resp := doDeleteLink(t, server.URL, "999", body)
				So(resp.StatusCode, ShouldEqual, http.StatusNotFound)
				resp.Body.Close()
			})

			Convey("Ссылка не найдена - 404", func() {
				svc.EXPECT().RemoveLink(mock.Anything, int64(1), mock.Anything).
					Return(nil, srverror.ErrLinkNotFound)

				body, _ := json.Marshal(map[string]interface{}{
					"link": "https://github.com/user/repo",
				})
				resp := doDeleteLink(t, server.URL, "1", body)
				So(resp.StatusCode, ShouldEqual, http.StatusNotFound)
				resp.Body.Close()
			})

			Convey("Неизвестная ошибка - ogen HandleError (400)", func() {
				svc.EXPECT().RemoveLink(mock.Anything, int64(1), mock.Anything).
					Return(nil, errors.New("unexpected"))

				body, _ := json.Marshal(map[string]interface{}{
					"link": "https://github.com/user/repo",
				})
				resp := doDeleteLink(t, server.URL, "1", body)
				So(resp.StatusCode, ShouldEqual, http.StatusBadRequest)
				resp.Body.Close()
			})
		})

		Convey("New", func() {
			Convey("Создание сервера с конфигурацией", func() {
				srv, err := New(
					config.ServerConfig{Host: "0.0.0.0", Port: "8081", Resistant: config.ServerResistantConfig{RateLimit: config.RateLimitConfig{NumCounters: 1, MaxCost: 1, BufferItems: 1}}},
					logger.NewNOPSlog(), svc)
				So(err, ShouldBeNil)
				So(srv, ShouldNotBeNil)
				So(srv.Addr, ShouldEqual, "0.0.0.0:8081")
			})
		})

		Convey("HandleError", func() {
			Convey("Возвращает 400 с JSON ошибкой", func() {
				w := httptest.NewRecorder()
				r := httptest.NewRequest(http.MethodPost, "/links", nil)
				HandleError(ctx, w, r, errors.New("validation error"))

				So(w.Code, ShouldEqual, http.StatusBadRequest)
				So(w.Header().Get("Content-Type"), ShouldEqual, "application/json")

				var result map[string]interface{}
				json.NewDecoder(w.Body).Decode(&result)
				So(result["code"], ShouldEqual, "400")
				So(result["exceptionMessage"], ShouldEqual, "validation error")
			})
		})
	})
}

func TestRateLimit_TC31_ExceedLimitGets429(t *testing.T) {
	Convey("Rate limiting TC-3.1", t, func() {
		svc := mocks.NewService(t)
		svc.EXPECT().GetLinks(mock.Anything, int64(1)).Return([]domain.Link{}, nil).Times(2)

		server := newTestServerWithCfg(t, svc, config.ServerConfig{
			Resistant: config.ServerResistantConfig{
				RateLimit: config.RateLimitConfig{
					RPS:         1,
					Burst:       2,
					TTL:         time.Minute,
					NumCounters: 1000,
					MaxCost:     1000,
					BufferItems: 64,
				},
			},
		})
		t.Cleanup(server.Close)

		okCount := 0
		tooManyCount := 0

		for range 5 {
			resp := doGetLinks(t, server.URL, "1")
			if resp.StatusCode == http.StatusOK {
				okCount++
			}
			if resp.StatusCode == http.StatusTooManyRequests {
				tooManyCount++
			}
			resp.Body.Close()
		}

		So(okCount, ShouldEqual, 2)
		So(tooManyCount, ShouldEqual, 3)
	})
}
