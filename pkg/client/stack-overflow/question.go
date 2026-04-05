package stackoverflow

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Question struct {
	QuestionID   int      `json:"question_id"`
	Title        string   `json:"title"`
	Score        int      `json:"score"`
	ViewCount    int      `json:"view_count"`
	AnswerCount  int      `json:"answer_count"`
	IsAnswered   bool     `json:"is_answered"`
	Tags         []string `json:"tags"`
	CreationDate int64    `json:"creation_date"`
	LastActivity int64    `json:"last_activity_date"`
	Link         string   `json:"link"`
	Owner        Owner    `json:"owner"`
}

type Owner struct {
	UserID      int    `json:"user_id"`
	DisplayName string `json:"display_name"`
	Reputation  int    `json:"reputation"`
	Link        string `json:"link"`
}

type Questions []Question

func (qs Questions) LastActivityTime() time.Time {
	return time.Unix(qs[0].LastActivity, 0)
}

func (c *Client) GetQuestion(ctx context.Context, questionID int64) (*Wrapper[[]Question, Question], error) {
	endpoint := fmt.Sprintf("%s/questions/%d", defaultBaseURL, questionID)

	var wrapper Wrapper[[]Question, Question]
	if err := c.get(ctx, endpoint, &wrapper); err != nil {
		return nil, fmt.Errorf("get question: %w", err)
	}

	if len(wrapper.Items) == 0 {
		return nil, errors.New("get question: empty result")
	}

	return &wrapper, nil
}
