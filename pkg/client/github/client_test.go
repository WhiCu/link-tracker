package github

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

func TestGitHubClient(t *testing.T) {
	log := logger.NewNOPSlog()
	ctx := t.Context()

	Convey("GitHub Client", t, func() {
		Convey("GetActivity - агрегирует PR и Issues", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				switch r.URL.Path {
				case "/repos/owner/repo/pulls":
					_ = json.NewEncoder(w).Encode(Pulls{
						{
							ID:        1,
							Title:     "New PR",
							Body:      strings.Repeat("p", 210),
							CreatedAt: time.Unix(100, 0),
							User:      User{Login: "pr-user"},
						},
					})
				case "/repos/owner/repo/issues":
					_ = json.NewEncoder(w).Encode(Issues{
						{
							ID:          2,
							Title:       "New Issue",
							Body:        "issue body",
							CreatedAt:   time.Unix(200, 0),
							User:        User{Login: "issue-user"},
							PullRequest: nil,
						},
						{
							ID:          3,
							Title:       "Issue that is PR",
							Body:        "skip me",
							CreatedAt:   time.Unix(300, 0),
							User:        User{Login: "skip-user"},
							PullRequest: &PullIssue{},
						},
					})
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			client := newAPIClientForServer(server.URL, log)

			result, err := client.GetActivity(ctx, "owner", "repo", time.Unix(10, 0))
			So(err, ShouldBeNil)
			So(result, ShouldHaveLength, 2)

			So(result[0].ID, ShouldEqual, 2)
			So(result[0].ActivityType, ShouldEqual, "issue")
			So(result[0].OwnerName, ShouldEqual, "issue-user")

			So(result[1].ID, ShouldEqual, 1)
			So(result[1].ActivityType, ShouldEqual, "pull_request")
			So(result[1].OwnerName, ShouldEqual, "pr-user")
			So(len([]rune(result[1].Preview)), ShouldEqual, 200)
		})

		Convey("GetActivity - фильтрует активности старше since", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				switch r.URL.Path {
				case "/repos/owner/repo/pulls":
					_ = json.NewEncoder(w).Encode(Pulls{
						{
							ID:        1,
							Title:     "Old PR",
							Body:      "old",
							CreatedAt: time.Unix(100, 0),
							User:      User{Login: "old-user"},
						},
					})
				case "/repos/owner/repo/issues":
					_ = json.NewEncoder(w).Encode(Issues{
						{
							ID:          2,
							Title:       "New Issue",
							Body:        "new",
							CreatedAt:   time.Unix(200, 0),
							User:        User{Login: "new-user"},
							PullRequest: nil,
						},
					})
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			client := newAPIClientForServer(server.URL, log)

			result, err := client.GetActivity(ctx, "owner", "repo", time.Unix(150, 0))
			So(err, ShouldBeNil)
			So(result, ShouldHaveLength, 1)
			So(result[0].ID, ShouldEqual, 2)
			So(result[0].Title, ShouldEqual, "New Issue")
		})

		Convey("GetActivity - ошибка pulls", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/repos/owner/repo/pulls" {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusForbidden)
					_ = json.NewEncoder(w).Encode(map[string]string{"message": "rate limit exceeded"})
					return
				}
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(struct{}{})
			}))
			defer server.Close()

			client := newAPIClientForServer(server.URL, log)
			result, err := client.GetActivity(ctx, "owner", "repo", time.Unix(0, 0))
			So(err, ShouldNotBeNil)
			So(result, ShouldBeNil)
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

		Convey("ParseGithubURL - корректный URL", func() {
			u, _ := url.Parse("https://github.com/owner/repo")
			owner, repo, err := ParseGithubURL(*u)
			So(err, ShouldBeNil)
			So(owner, ShouldEqual, "owner")
			So(repo, ShouldEqual, "repo")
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
