package client

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/github"
	stackoverflow "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client/stack-overflow"
)

type CheckResult struct {
	Updated     bool
	UpdatedAt   time.Time
	Description string
}

func (c *Client) CheckForUpdates(ctx context.Context, link url.URL, since time.Time) (*CheckResult, error) {
	switch {
	case github.IsGithubURL(link):
		return c.checkGitHub(ctx, link, since)
	case stackoverflow.IsStackOverflowURL(link):
		return c.checkStackOverflow(ctx, link, since)
	default:
		return nil, errors.New("unsupported link")
	}
}

func (c *Client) checkGitHub(ctx context.Context, link url.URL, since time.Time) (*CheckResult, error) {
	activities, err := c.GitHubClient.Check(ctx, link, since)
	if err != nil {
		return nil, fmt.Errorf("github: %w", err)
	}

	if len(activities) == 0 {
		return &CheckResult{Updated: false}, nil
	}

	return &CheckResult{
		Updated:     true,
		UpdatedAt:   activities.LastActivityTime(),
		Description: formatGitHubActivities(activities),
	}, nil
}

func (c *Client) checkStackOverflow(ctx context.Context, link url.URL, since time.Time) (*CheckResult, error) {
	wrapper, err := c.StackOverflowClient.Check(ctx, link, since)
	if err != nil {
		return nil, fmt.Errorf("stackoverflow: %w", err)
	}

	if len(wrapper.Items) == 0 {
		return &CheckResult{Updated: false}, nil
	}

	return &CheckResult{
		Updated:     true,
		UpdatedAt:   wrapper.Items.LastAnswerTime(),
		Description: formatStackOverflowAnswers(wrapper.Items),
	}, nil
}

func formatStackOverflowAnswers(answers []stackoverflow.Answer) string {
	sb := &strings.Builder{}
	fmt.Fprintln(sb, "New answers on Stack Overflow:")

	for _, a := range answers {
		fmt.Fprintf(sb, "-	[%d] %s (score: %d)\n", a.AnswerID, a.Owner.DisplayName, a.Score)
	}

	return sb.String()
}

func formatGitHubActivities(activities []github.Activity) string {
	sb := &strings.Builder{}
	fmt.Fprintln(sb, "New activities on GitHub:")

	for _, a := range activities {
		fmt.Fprintf(sb, "-	[%s]@%s (%s)%s\n", a.After, a.Actor.Login, a.ActivityType, a.Ref)
	}

	return sb.String()
}
