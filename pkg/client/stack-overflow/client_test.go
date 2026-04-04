package stackoverflow

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/whicu-modules/logger"

	. "github.com/smartystreets/goconvey/convey"
)

func TestStackOverflowClient(t *testing.T) {
	log := logger.NewNOPSlog()
	ctx := t.Context()

	Convey("StackOverflow Client", t, func() {
		Convey("GetActivity - агрегирует ответы и комментарии", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				switch r.URL.Path {
				case "/2.3/questions/123":
					_ = json.NewEncoder(w).Encode(Wrapper[[]Question, Question]{
						Items: []Question{{QuestionID: 123, Title: "How to test client"}},
					})
				case "/2.3/questions/123/answers":
					_ = json.NewEncoder(w).Encode(Wrapper[Answers, Answer]{
						Items: Answers{{
							AnswerID:     1,
							CreationDate: 100,
							Body:         strings.Repeat("a", 250),
							Owner:        Owner{DisplayName: "answerer"},
						}},
					})
				case "/2.3/questions/123/comments":
					_ = json.NewEncoder(w).Encode(Wrapper[Comments, Comment]{
						Items: Comments{{
							CommentID:    2,
							CreationDate: 200,
							Body:         "new comment",
							Owner:        Owner{DisplayName: "commenter"},
						}},
					})
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			client := newAPIClientForServer(server.URL, log)

			result, err := client.GetActivity(ctx, 123, time.Unix(10, 0))
			So(err, ShouldBeNil)
			So(result, ShouldHaveLength, 2)

			So(result[0].ID, ShouldEqual, 2)
			So(result[0].ActivityType, ShouldEqual, "comment")
			So(result[0].OwnerName, ShouldEqual, "commenter")
			So(result[0].QuestionTitle, ShouldEqual, "How to test client")

			So(result[1].ID, ShouldEqual, 1)
			So(result[1].ActivityType, ShouldEqual, "answer")
			So(len([]rune(result[1].Preview)), ShouldEqual, 200)
		})

		Convey("GetActivity - ошибка вопроса", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/2.3/questions/123" {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(struct{}{})
			}))
			defer server.Close()

			client := newAPIClientForServer(server.URL, log)
			result, err := client.GetActivity(ctx, 123, time.Unix(0, 0))
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
			So(err.Error(), ShouldContainSubstring, "get question")
		})

		Convey("GetQuestion - пустой items", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(Wrapper[[]Question, Question]{Items: []Question{}})
			}))
			defer server.Close()

			client := newAPIClientForServer(server.URL, log)
			result, err := client.GetQuestion(ctx, 123)
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
			So(err.Error(), ShouldContainSubstring, "empty result")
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

type rewriteTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (t *rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = t.target.Scheme
	clone.URL.Host = t.target.Host
	return t.base.RoundTrip(clone)
}

func newAPIClientForServer(serverURL string, log *slog.Logger) *Client {
	target, _ := url.Parse(serverURL)
	transport := &rewriteTransport{target: target, base: http.DefaultTransport}

	return &Client{
		httpClient: &http.Client{Transport: transport},
		log:        log,
	}
}
