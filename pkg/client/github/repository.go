package github

import (
	"context"
	"fmt"
	"time"
)

type Repository struct {
	ID          int64     `json:"id"`
	FullName    string    `json:"full_name"`
	Description string    `json:"description"`
	HTMLURL     string    `json:"html_url"`
	PushedAt    time.Time `json:"pushed_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (c *Client) GetRepository(ctx context.Context, owner, repo string) (*Repository, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/%s", defaultBaseURL, owner, repo)

	var repository Repository
	if err := c.get(ctx, endpoint, &repository); err != nil {
		return nil, err
	}

	return &repository, nil
}
