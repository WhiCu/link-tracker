package github

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

type PullIssue struct{}

type Issue struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	CreatedAt   time.Time  `json:"created_at"`
	HtmlURL     string     `json:"html_url"`
	User        User       `json:"user"`
	PullRequest *PullIssue `json:"pull_request"`
}

type Issues []Issue

func (c *Client) GetIssues(ctx context.Context, owner, repo string, since time.Time) (Issues, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/%s/issues", defaultBaseURL, owner, repo)

	params := url.Values{}
	params.Set("state", "all")
	params.Set("sort", "updated")
	params.Set("direction", "desc")
	params.Set("per_page", "10")
	endpoint += "?" + params.Encode()

	var issues Issues
	if err := c.get(ctx, endpoint, &issues); err != nil {
		return nil, fmt.Errorf("get issues: %w", err)
	}

	return issues, nil
}
