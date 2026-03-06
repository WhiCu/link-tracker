package stackoverflow

import (
	"context"
	"fmt"
	"time"
)

type Answer struct {
	AnswerID         int   `json:"answer_id"`
	QuestionID       int   `json:"question_id"`
	Score            int   `json:"score"`
	IsAccepted       bool  `json:"is_accepted"`
	CreationDate     int64 `json:"creation_date"`
	LastActivityDate int64 `json:"last_activity_date"`
	Owner            Owner `json:"owner"`
}

type Answers []Answer

func (as Answers) LastAnswerTime() time.Time {
	return time.Unix(as[0].LastActivityDate, 0)
}

func (c *Client) GetAnswer(ctx context.Context, questionID int64, since time.Time) (*Wrapper[Answers, Answer], error) {
	endpoint := fmt.Sprintf("%s/questions/%d/answers", defaultBaseURL, questionID)
	if since.After(time.Unix(0, 0)) {
		endpoint += fmt.Sprintf("?fromdate=%d", since.Unix())
	}

	var wrapper Wrapper[Answers, Answer]
	if err := c.get(ctx, endpoint, &wrapper); err != nil {
		return nil, fmt.Errorf("get answer: %w", err)
	}

	return &wrapper, nil
}
