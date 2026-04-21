package stackoverflow

import (
	"context"
	"fmt"
	"time"
)

type Comment struct {
	CommentID    int    `json:"comment_id"`
	PostID       int    `json:"post_id"`
	CreationDate int64  `json:"creation_date"`
	Body         string `json:"body"`
	Owner        Owner  `json:"owner"`
}

type Comments []Comment

func (cs Comments) LastCommentTime() time.Time {
	return time.Unix(cs[0].CreationDate, 0)
}

func (c *Client) GetComments(ctx context.Context, questionID int64, since time.Time) (*Wrapper[Comments, Comment], error) {
	endpoint := fmt.Sprintf("%s/questions/%d/comments", defaultBaseURL, questionID)
	endpoint = withFromDate(endpoint, since)

	var wrapper Wrapper[Comments, Comment]
	if err := c.get(ctx, endpoint, &wrapper); err != nil {
		return nil, fmt.Errorf("get comments: %w", err)
	}

	return &wrapper, nil
}
