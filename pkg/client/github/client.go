package github

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	clterror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/error"
)

const defaultBaseURL = "https://api.github.com"

type Client struct {
	httpClient *http.Client
	token      string
	log        *slog.Logger
}

func NewClient(client *http.Client, token string, log *slog.Logger) *Client {
	return &Client{
		httpClient: client,
		token:      token,
		log:        log,
	}
}

func (c *Client) Check(ctx context.Context, link url.URL, since time.Time) (Activities, error) {
	owner, repo, err := ParseGithubURL(link)

	if err != nil {
		return nil, err
	}

	return c.GetActivity(ctx, owner, repo, since)
}

func (c *Client) get(ctx context.Context, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	c.setHeaders(req)

	c.log.Debug("github api request", slog.String("req", req.URL.Path))
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if statusErr := checkStatus(resp); statusErr != nil {
		return statusErr
	}

	if decodeErr := json.NewDecoder(resp.Body).Decode(out); decodeErr != nil {
		return fmt.Errorf("decode response: %w", decodeErr)
	}

	return nil
}

func checkStatus(resp *http.Response) error {
	if resp.StatusCode == http.StatusOK {
		return nil
	}

	var ghErr struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ghErr); err != nil {
		return fmt.Errorf("github api error %d: unable to decode error message: %w", resp.StatusCode, err)
	}
	return fmt.Errorf("github api unexpected status: %w", clterror.NewUnexpectedStatusError(resp.StatusCode))
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "link-tracker")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
}
