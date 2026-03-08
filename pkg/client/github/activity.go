package github

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

type Activity struct {
	ID           int       `json:"id"`            // ID активности
	Timestamp    time.Time `json:"timestamp"`     // время когда активность произошла
	ActivityType string    `json:"activity_type"` // тип активности
	Actor        Actor     `json:"actor"`         // кто совершил активность
	Ref          string    `json:"ref"`           // ветка/тег
	Before       string    `json:"before"`        // SHA до
	After        string    `json:"after"`         // SHA после
}

type Activities []Activity

func (as Activities) LastActivityTime() time.Time {
	return as[0].Timestamp
}

type Actor struct {
	Login string `json:"login"`
}

func (c *Client) GetActivity(ctx context.Context, owner, repo string, since time.Time) (Activities, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/%s/activity", defaultBaseURL, owner, repo)

	params := url.Values{}
	params.Set("direction", "desc")
	params.Set("per_page", "10") // TODO: пока что максимум 10 активностей, но потом желательно как-то это настраивать
	endpoint += "?" + params.Encode()

	var activities []Activity
	if err := c.get(ctx, endpoint, &activities); err != nil {
		return nil, err
	}

	var result Activities
	for _, a := range activities {
		if a.Timestamp.After(since) {
			result = append(result, a)
		}
	}

	return result, nil
}
