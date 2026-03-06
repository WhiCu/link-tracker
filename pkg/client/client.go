package client

import (
	"log/slog"
	"net/http"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/github"
	stackoverflow "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/stack-overflow"
)

// type ClientInterface interface {
// 	Check(link string) (any, error)
// }

// FIXME: Пока что всё довольно тесно связано, но в будущем попытаюсь исправить
type Client struct {
	httpclient          *http.Client
	GitHubClient        *github.Client
	StackOverflowClient *stackoverflow.Client
}

func NewClient(gitgubToken string, stackOverflowKey string, log *slog.Logger) *Client {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	return &Client{
		httpclient:          client,
		GitHubClient:        github.NewClient(client, gitgubToken, log.With(slog.String("client", "github"))),
		StackOverflowClient: stackoverflow.NewClient(client, stackOverflowKey, log.With(slog.String("client", "stackoverflow"))),
	}
}

// func (c *Client) CheckActivity(link url.URL, since time.Time) ([]github.Activity, error) {
// 	switch {
// 	case github.IsGithubURL(link):
// 		return c.GitHubClient.Check(context.Background(), link, since)
// 	case stackoverflow.IsStackOverflowURL(link):
// 		return c.StackOverflowClient.Check(context.Background(), link)
// 	default:
// 		return nil, errors.New("unsupported link")
// 	}
// }
