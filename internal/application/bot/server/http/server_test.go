package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/bot/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/http/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/mock"
)

func newTestServer(t *testing.T, svc Service) *httptest.Server {
	t.Helper()
	srv, err := New(config.ServerConfig{}, logger.NewNOPSlog(), svc)
	if err != nil {
		t.Fatal(err)
	}
	return httptest.NewServer(srv.Handler)
}

func jsonBody(v any) *bytes.Reader {
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}

func TestBotHTTPServer(t *testing.T) {
	ctx := t.Context()
	Convey("Bot HTTP Server", t, func() {
		svc := mocks.NewService(t)
		server := newTestServer(t, svc)
		client := server.Client()
		defer server.Close()

		Convey("UpdatesPost", func() {
			Convey("Успешная отправка обновления", func() {
				svc.EXPECT().SendUpdate(mock.Anything, mock.Anything).Return(nil)

				body := jsonBody(map[string]interface{}{
					"id":          1,
					"url":         "https://github.com/user/repo",
					"description": "New commit",
					"tgChatIds":   []int64{1, 2},
				})

				resp, err := client.Post(server.URL+"/updates", "application/json", body)
				So(err, ShouldBeNil)
				So(resp.StatusCode, ShouldEqual, http.StatusOK)
				resp.Body.Close()
			})

			Convey("Пустой JSON - все поля optional", func() {
				svc.EXPECT().SendUpdate(mock.Anything, mock.Anything).Return(nil)

				resp, err := client.Post(server.URL+"/updates", "application/json", bytes.NewReader([]byte("{}")))
				So(err, ShouldBeNil)
				So(resp.StatusCode, ShouldEqual, http.StatusOK)
				resp.Body.Close()
			})

			Convey("Некорректный JSON - 400 Bad Request", func() {
				resp, err := client.Post(server.URL+"/updates", "application/json", bytes.NewReader([]byte("broken")))
				So(err, ShouldBeNil)
				So(resp.StatusCode, ShouldEqual, http.StatusBadRequest)
				resp.Body.Close()
			})

			Convey("Ошибка сервиса - возврат ApiErrorResponse (400)", func() {
				svc.EXPECT().SendUpdate(mock.Anything, mock.Anything).Return(errors.New("service failure"))

				body := jsonBody(map[string]interface{}{
					"id":          1,
					"url":         "https://github.com/user/repo",
					"description": "update",
					"tgChatIds":   []int64{1},
				})

				resp, err := client.Post(server.URL+"/updates", "application/json", body)
				So(err, ShouldBeNil)
				So(resp.StatusCode, ShouldEqual, http.StatusBadRequest)

				var result map[string]interface{}
				json.NewDecoder(resp.Body).Decode(&result)
				resp.Body.Close()

				So(result["description"], ShouldNotBeEmpty)
			})

			Convey("Конвертация apiLinkUpdateToDomain сохраняет поля", func() {
				var captured domain.LinkUpdate
				svc.EXPECT().SendUpdate(mock.Anything, mock.Anything).
					RunAndReturn(func(_ context.Context, upd domain.LinkUpdate) error {
						captured = upd
						return nil
					})

				body := jsonBody(map[string]interface{}{
					"id":          42,
					"url":         "https://github.com/user/repo",
					"description": "test desc",
					"tgChatIds":   []int64{10, 20},
				})

				resp, err := client.Post(server.URL+"/updates", "application/json", body)
				So(err, ShouldBeNil)
				So(resp.StatusCode, ShouldEqual, http.StatusOK)
				resp.Body.Close()

				So(captured.ID, ShouldEqual, 42)
				So(captured.Description, ShouldEqual, "test desc")
				So(captured.TgChatIDs, ShouldResemble, []int64{10, 20})
				So(captured.URL.String(), ShouldEqual, "https://github.com/user/repo")
			})
		})

		Convey("New", func() {
			Convey("Создание сервера с валидной конфигурацией", func() {
				srv, err := New(config.ServerConfig{Host: "0.0.0.0", Port: "8080"}, logger.NewNOPSlog(), svc)
				So(err, ShouldBeNil)
				So(srv, ShouldNotBeNil)
				So(srv.Addr, ShouldEqual, "0.0.0.0:8080")
			})
		})

		Convey("HandleError", func() {
			Convey("Возвращает 400 с JSON ошибкой", func() {
				w := httptest.NewRecorder()
				r := httptest.NewRequest(http.MethodPost, "/updates", nil)
				HandleError(ctx, w, r, errors.New("test error"))

				So(w.Code, ShouldEqual, http.StatusBadRequest)
				So(w.Header().Get("Content-Type"), ShouldEqual, "application/json")

				var result map[string]interface{}
				json.NewDecoder(w.Body).Decode(&result)
				So(result["code"], ShouldEqual, "400")
				So(result["exceptionMessage"], ShouldEqual, "test error")
			})
		})

		Convey("apiLinkUpdateToDomain", func() {
			Convey("Преобразование без URL - значения по умолчанию", func() {
				result := apiLinkUpdateToDomain(&api.LinkUpdate{})
				So(result.ID, ShouldEqual, 0)
				So(result.Description, ShouldBeEmpty)
				So(result.TgChatIDs, ShouldBeNil)
			})
		})
	})
}
