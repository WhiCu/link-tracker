package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/github"
	stackoverflow "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/stack-overflow"

	. "github.com/smartystreets/goconvey/convey"
)

func TestCheckForUpdates(t *testing.T) {
	log := logger.NewNOPSlog()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	}))
	client := server.Client()
	c := NewClient("", "", log, client)

	Convey("CheckForUpdates", t, func() {
		Convey("Неподдерживаемый хост - ошибка", func() {
			u, _ := url.Parse("https://example.com/page")

			result, err := c.CheckForUpdates(context.Background(), *u, time.Now())
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
			So(err.Error(), ShouldContainSubstring, "unsupported")
		})

		Convey("GitHub: форматирование активностей", func() {
			activities := []github.Activity{
				{
					ID:           1,
					Timestamp:    time.Now(),
					ActivityType: "push",
					Actor:        github.Actor{Login: "user1"},
					Ref:          "refs/heads/main",
					After:        "abc123",
				},
			}

			result := formatGitHubActivities(activities)
			So(result, ShouldContainSubstring, "New activities on GitHub")
			So(result, ShouldContainSubstring, "user1")
		})

		Convey("StackOverflow: форматирование ответов", func() {
			answers := []stackoverflow.Answer{
				{AnswerID: 1, Score: 5, Owner: stackoverflow.Owner{DisplayName: "answerer"}},
			}
			result := formatStackOverflowAnswers(answers)
			So(result, ShouldContainSubstring, "New answers on Stack Overflow")
			So(result, ShouldContainSubstring, "answerer")
		})
	})
}
