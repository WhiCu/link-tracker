package github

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

func TestGitHubClient(t *testing.T) {
	log := logger.NewNOPSlog()
	ctx := t.Context()

	Convey("GitHub Client", t, func() {
		Convey("Check - успешный ответ с активностями", func() {
			activities := []Activity{
				{
					ID:           1,
					Timestamp:    time.Now(),
					ActivityType: "push",
					Actor:        Actor{Login: "user1"},
					Ref:          "refs/heads/main",
					After:        "abc123",
				},
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(activities)
			}))
			defer server.Close()

			client := &Client{
				httpClient: server.Client(),
				token:      "test-token",
				log:        log,
			}

			result, err := client.getActivity(ctx, server.URL, time.Now().Add(-1*time.Hour))
			So(err, ShouldBeNil)
			So(result, ShouldHaveLength, 1)
			So(result[0].ActivityType, ShouldEqual, "push")
		})

		Convey("Check - HTTP ошибка (403)", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				json.NewEncoder(w).Encode(map[string]string{"message": "rate limit exceeded"})
			}))
			defer server.Close()

			client := &Client{
				httpClient: server.Client(),
				token:      "test-token",
				log:        log,
			}

			result, err := client.getActivity(ctx, server.URL, time.Now().Add(-1*time.Hour))
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
			So(err.Error(), ShouldContainSubstring, "403")
		})

		Convey("Check - некорректное тело ответа", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte("not json"))
			}))
			defer server.Close()

			client := &Client{
				httpClient: server.Client(),
				token:      "test-token",
				log:        log,
			}

			result, err := client.getActivity(ctx, server.URL, time.Now().Add(-1*time.Hour))
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
		})

		Convey("Check - пустой массив активностей", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode([]Activity{})
			}))
			defer server.Close()

			client := &Client{
				httpClient: server.Client(),
				token:      "test-token",
				log:        log,
			}

			result, err := client.getActivity(ctx, server.URL, time.Now().Add(-1*time.Hour))
			So(err, ShouldBeNil)
			So(result, ShouldHaveLength, 0)
		})

		Convey("Check - HTTP 500 с невалидным JSON ошибки", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("internal server error"))
			}))
			defer server.Close()

			client := &Client{
				httpClient: server.Client(),
				token:      "test-token",
				log:        log,
			}

			result, err := client.getActivity(ctx, server.URL, time.Now().Add(-1*time.Hour))
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
			So(err.Error(), ShouldContainSubstring, "500")
		})
	})

	Convey("GitHub URL parsing", t, func() {
		Convey("IsGithubURL - корректные URL", func() {
			u, _ := url.Parse("https://github.com/user/repo")
			So(IsGithubURL(*u), ShouldBeTrue)
		})

		Convey("IsGithubURL - некорректный хост", func() {
			u, _ := url.Parse("https://gitlab.com/user/repo")
			So(IsGithubURL(*u), ShouldBeFalse)
		})

		Convey("IsGithubURL - некорректный путь", func() {
			u, _ := url.Parse("https://github.com/user")
			So(IsGithubURL(*u), ShouldBeFalse)
		})

		Convey("ParseGithubURL - корректный URL", func() {
			u, _ := url.Parse("https://github.com/owner/repo")
			owner, repo, err := ParseGithubURL(*u)
			So(err, ShouldBeNil)
			So(owner, ShouldEqual, "owner")
			So(repo, ShouldEqual, "repo")
		})

		Convey("ParseGithubURL - URL с .git суффиксом", func() {
			u, _ := url.Parse("https://github.com/owner/repo.git")
			owner, repo, err := ParseGithubURL(*u)
			So(err, ShouldBeNil)
			So(owner, ShouldEqual, "owner")
			So(repo, ShouldEqual, "repo")
		})

		Convey("ParseGithubURL - некорректный URL", func() {
			u, _ := url.Parse("https://github.com/user")
			_, _, err := ParseGithubURL(*u)
			So(err, ShouldNotBeNil)
		})
	})
}

func (c *Client) getActivity(ctx context.Context, endpoint string, since time.Time) (Activities, error) {
	var activities []Activity
	if err := c.get(ctx, endpoint, &activities); err != nil {
		return nil, err
	}
	var result Activities
	for _, a := range activities {
		if a.Timestamp.After(since) {
			result = append(result, a)
		}
	}
	return result, nil
}
