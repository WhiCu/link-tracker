package github

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

type User struct {
	Login string `json:"login"`
}

type Pull struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	HtmlURL   string    `json:"html_url"`
	CreatedAt time.Time `json:"created_at"`
	User      User      `json:"user"`
}

type Pulls []Pull

func (c *Client) GetPulls(ctx context.Context, owner, repo string, since time.Time) (Pulls, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/%s/pulls", defaultBaseURL, owner, repo)

	params := url.Values{}
	params.Set("state", "all")
	params.Set("sort", "updated")
	params.Set("direction", "desc")
	params.Set("per_page", "10")
	endpoint += "?" + params.Encode()

	var pulls Pulls
	if err := c.get(ctx, endpoint, &pulls); err != nil {
		return nil, fmt.Errorf("get pulls: %w", err)
	}

	return pulls, nil
}
