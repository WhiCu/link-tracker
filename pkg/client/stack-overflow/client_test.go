package stackoverflow

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"

	. "github.com/smartystreets/goconvey/convey"
)

func TestStackOverflowClient(t *testing.T) {
	log := logger.NewNOPSlog()
	ctx := t.Context()

	Convey("StackOverflow Client", t, func() {
		Convey("Check - успешный ответ с ответами", func() {
			wrapper := Wrapper[Answers, Answer]{
				Items: Answers{
					{
						AnswerID:         1,
						Score:            10,
						LastActivityDate: time.Now().Unix(),
						Owner:            Owner{DisplayName: "testuser"},
					},
				},
				HasMore: false,
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(wrapper)
			}))
			defer server.Close()

			client := &Client{
				httpClient: server.Client(),
				token:      "",
				log:        log,
			}

			result, err := client.getAnswerFromURL(ctx, server.URL)
			So(err, ShouldBeNil)
			So(result.Items, ShouldHaveLength, 1)
			So(result.Items[0].Score, ShouldEqual, 10)
		})

		Convey("Check - HTTP 500", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			}))
			defer server.Close()

			client := &Client{
				httpClient: server.Client(),
				token:      "",
				log:        log,
			}

			result, err := client.getAnswerFromURL(ctx, server.URL)
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
			So(err.Error(), ShouldContainSubstring, "500")
		})

		Convey("Check - некорректное тело ответа", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte("{invalid json"))
			}))
			defer server.Close()

			client := &Client{
				httpClient: server.Client(),
				token:      "",
				log:        log,
			}

			result, err := client.getAnswerFromURL(ctx, server.URL)
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
		})

		Convey("Check - пустой список ответов", func() {
			wrapper := Wrapper[Answers, Answer]{
				Items:   Answers{},
				HasMore: false,
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(wrapper)
			}))
			defer server.Close()

			client := &Client{
				httpClient: server.Client(),
				token:      "",
				log:        log,
			}

			result, err := client.getAnswerFromURL(ctx, server.URL)
			So(err, ShouldBeNil)
			So(result.Items, ShouldHaveLength, 0)
		})

		Convey("Check - HTTP 429 (rate limit)", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusTooManyRequests)
			}))
			defer server.Close()

			client := &Client{
				httpClient: server.Client(),
				token:      "",
				log:        log,
			}

			result, err := client.getAnswerFromURL(ctx, server.URL)
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
		})
	})

	Convey("StackOverflow URL parsing", t, func() {
		Convey("IsStackOverflowURL - корректный URL", func() {
			u, _ := url.Parse("https://stackoverflow.com/questions/12345/some-title")
			So(IsStackOverflowURL(*u), ShouldBeTrue)
		})

		Convey("IsStackOverflowURL - некорректный хост", func() {
			u, _ := url.Parse("https://example.com/questions/12345")
			So(IsStackOverflowURL(*u), ShouldBeFalse)
		})

		Convey("IsStackOverflowURL - некорректный путь", func() {
			u, _ := url.Parse("https://stackoverflow.com/users/12345")
			So(IsStackOverflowURL(*u), ShouldBeFalse)
		})

		Convey("ParseQuestionID - корректный URL", func() {
			u, _ := url.Parse("https://stackoverflow.com/questions/12345/some-title")
			id, err := ParseQuestionID(*u)
			So(err, ShouldBeNil)
			So(id, ShouldEqual, 12345)
		})

		Convey("ParseQuestionID - некорректный URL", func() {
			u, _ := url.Parse("https://stackoverflow.com/users/12345")
			_, err := ParseQuestionID(*u)
			So(err, ShouldNotBeNil)
		})
	})
}

func (c *Client) getAnswerFromURL(ctx context.Context, endpoint string) (*Wrapper[Answers, Answer], error) {
	var wrapper Wrapper[Answers, Answer]
	if err := c.get(ctx, endpoint, &wrapper); err != nil {
		return nil, err
	}
	return &wrapper, nil
}
