package stackoverflow

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"time"
)

var soQuestionRegex = regexp.MustCompile(`^/questions/(\d+)(?:/[^/]*)?/?$`)

func IsStackOverflowURL(link url.URL) bool {
	return link.Host == "stackoverflow.com" && soQuestionRegex.MatchString(link.Path)
}

const defaultBaseURL = "https://api.stackexchange.com/2.3"

func ParseQuestionID(link url.URL) (int64, error) {
	matches := soQuestionRegex.FindStringSubmatch(link.Path)
	if matches == nil {
		return 0, fmt.Errorf("invalid stackoverflow question URL: %q", link.String())
	}

	id, err := strconv.ParseInt(matches[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse question id: %w", err)
	}

	return id, nil
}

func (c *Client) Check(ctx context.Context, link url.URL, since time.Time) (Activities, error) {
	id, err := ParseQuestionID(link)
	if err != nil {
		return nil, err
	}
	return c.GetActivity(ctx, id, since)
}

func (c *Client) GetActivity(ctx context.Context, questionID int64, since time.Time) (Activities, error) {
	questionsWrapper, err := c.GetQuestion(ctx, questionID)
	if err != nil {
		return nil, err
	}
	question := questionsWrapper.Items[0]

	answers, err := c.GetAnswer(ctx, questionID, since)
	if err != nil {
		return nil, err
	}

	comments, err := c.GetComments(ctx, questionID, since)
	if err != nil {
		return nil, err
	}

	result := make(Activities, 0, len(answers.Items)+len(comments.Items))
	for _, answer := range answers.Items {
		timestamp := time.Unix(answer.CreationDate, 0)
		result.AddActivity(
			NewActivity(answer.AnswerID, question.Title, answer.Owner.DisplayName, "answer", answer.Body, question.Link, timestamp),
		)
	}

	for _, comment := range comments.Items {
		timestamp := time.Unix(comment.CreationDate, 0)
		result.AddActivity(
			NewActivity(comment.CommentID, question.Title, comment.Owner.DisplayName, "comment", comment.Body, question.Link, timestamp),
		)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.After(result[j].Timestamp)
	})

	return result, nil
}

func withFromDate(endpoint string, since time.Time) string {
	if !since.After(time.Unix(0, 0)) {
		return endpoint
	}

	query := url.Values{}
	query.Set("fromdate", strconv.FormatInt(since.Unix(), 10))
	return endpoint + "?" + query.Encode()
}
