package client

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/whicu-modules/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/github"
	stackoverflow "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/stack-overflow"

	. "github.com/smartystreets/goconvey/convey"
)

func TestCheckForUpdates(t *testing.T) {
	log := logger.NewNOPSlog()
	ctx := t.Context()
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
	}))
	client := server.Client()
	c := NewClient("", "", log, client, time.UTC)

	Convey("CheckForUpdates", t, func() {
		Convey("Неподдерживаемый хост - ошибка", func() {
			u, _ := url.Parse("https://example.com/page")

			result, err := c.CheckForUpdates(ctx, *u, time.Now())
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
			So(err.Error(), ShouldContainSubstring, "unsupported")
		})

		Convey("GitHub: форматирование активностей", func() {
			activities := github.Activities{
				{
					ID:           1,
					Timestamp:    time.Now(),
					ActivityType: "pull_request",
					OwnerName:    "user1",
					Title:        "Add feature",
					Preview:      "details",
				},
			}

			result := activities.String()
			So(result, ShouldContainSubstring, "New GitHub activity")
			So(result, ShouldContainSubstring, "user1")
		})

		Convey("StackOverflow: форматирование активностей", func() {
			activities := stackoverflow.Activities{
				{
					ID:            1,
					Timestamp:     time.Now(),
					ActivityType:  "answer",
					OwnerName:     "answerer",
					QuestionTitle: "How to test",
					Preview:       "example",
				},
			}
			result := activities.String()
			So(result, ShouldContainSubstring, "New Stack Overflow activity")
			So(result, ShouldContainSubstring, "answerer")
		})
	})
}
