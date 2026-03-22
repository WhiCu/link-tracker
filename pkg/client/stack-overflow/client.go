package stackoverflow

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	clterror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/error"
)

const defaultBaseURL = "https://api.stackexchange.com/2.3"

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

func (c *Client) get(ctx context.Context, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("stackoverflow: create request: %w", err)
	}

	c.setHeaders(req)
	c.setQuery(req)

	c.log.Debug("stackoverflow api request", slog.String("req", req.URL.Path))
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

	return fmt.Errorf("stackoverflow api unexpected status: %w", clterror.NewUnexpectedStatusError(resp.StatusCode))
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "link-tracker")
}
func (c *Client) setQuery(req *http.Request) {
	params := req.URL.Query()
	if c.token != "" {
		params.Set("key", c.token)
	}
	params.Set("site", "stackoverflow")
	params.Set("order", "desc")
	params.Set("sort", "activity")
	req.URL.RawQuery = params.Encode()
}
