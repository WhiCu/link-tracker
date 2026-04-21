package client

import (
	"log/slog"
	"net/http"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/github"
	stackoverflow "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/stack-overflow"
)

// Client wraps source-specific clients used by the update checker.
type Client struct {
	httpclient          *http.Client
	GitHubClient        *github.Client
	StackOverflowClient *stackoverflow.Client
	local               *time.Location
}

func NewClient(gitgubToken string, stackOverflowKey string, log *slog.Logger, client *http.Client, local *time.Location) *Client {
	return &Client{
		httpclient:          client,
		GitHubClient:        github.NewClient(client, gitgubToken, log.With(slog.String("client", "github"))),
		StackOverflowClient: stackoverflow.NewClient(client, stackOverflowKey, log.With(slog.String("client", "stackoverflow"))),
		local:               local,
	}
}
