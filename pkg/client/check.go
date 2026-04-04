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
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/markdown"
)

type Update struct {
	Link        url.URL
	Description string
}

type CheckResult struct {
	Updated   bool
	UpdatedAt time.Time
	Preview   string
	Updates   []Update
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
		Updated:   true,
		UpdatedAt: activities.LastActivityTime(),
		Preview:   "",
		Updates:   GitHubActivitiesToUpdates(link, activities),
	}, nil
}

func GitHubActivitiesToUpdates(link url.URL, activities github.Activities) []Update {
	var updates []Update

	for _, a := range activities {
		sb := &strings.Builder{}
		fmt.Fprintln(sb, "🔔⬜️⬛️ *New GitHub Activity*")
		fmt.Fprintln(sb, "")
		fmt.Fprintf(sb, "*Title*: %s\n", markdown.MarkdownV2Replacer(a.Title))
		fmt.Fprintf(sb, "🏷 %s · 👤 %s\n", markdown.MarkdownV2Replacer(a.ActivityType), markdown.MarkdownV2Replacer(a.OwnerName))
		fmt.Fprintf(sb, "*Created*: %s\n", markdown.MarkdownV2Replacer(a.Timestamp.Format(time.RFC1123)))
		if a.Preview != "" {
			fmt.Fprintln(sb, "")
			fmt.Fprintf(sb, "_%s_\n", markdown.MarkdownV2Replacer(a.Preview))
		}
		fmt.Fprintln(sb, "")
		fmt.Fprintf(sb, "[GitHub](%s)\n", markdown.MarkdownV2Replacer(a.HtmlURL))
		updates = append(updates, Update{
			Link:        link,
			Description: sb.String(),
		})
	}
	return updates
}

func (c *Client) checkStackOverflow(ctx context.Context, link url.URL, since time.Time) (*CheckResult, error) {
	activities, err := c.StackOverflowClient.Check(ctx, link, since)
	if err != nil {
		return nil, fmt.Errorf("stackoverflow: %w", err)
	}

	if len(activities) == 0 {
		return &CheckResult{Updated: false}, nil
	}

	return &CheckResult{
		Updated:   true,
		UpdatedAt: activities.LastActivityTime(),
		Updates:   StackOverflowActivitiesToUpdates(link, activities),
	}, nil
}

func StackOverflowActivitiesToUpdates(link url.URL, activities stackoverflow.Activities) []Update {
	var updates []Update

	for _, a := range activities {
		sb := &strings.Builder{}
		fmt.Fprintln(sb, "🔔🟧⬛️ *New Stack Overflow activity:*")
		fmt.Fprintln(sb, "")
		fmt.Fprintf(sb, "*Title*: %s\n", markdown.MarkdownV2Replacer(a.QuestionTitle))
		fmt.Fprintf(sb, "🏷 %s · 👤 %s\n", markdown.MarkdownV2Replacer(a.ActivityType), markdown.MarkdownV2Replacer(a.OwnerName))
		fmt.Fprintf(sb, "*Created*: %s\n", markdown.MarkdownV2Replacer(a.Timestamp.Format(time.RFC1123)))
		if a.Preview != "" {
			fmt.Fprintln(sb, "")
			fmt.Fprintf(sb, "*Preview*:\n```\n%s\n```\n", markdown.MarkdownV2Replacer(a.Preview))
		}
		fmt.Fprintln(sb, "")
		fmt.Fprintf(sb, "[Stack Overflow](%s)\n", markdown.MarkdownV2Replacer(a.HtmlURL))
		updates = append(updates, Update{
			Link:        link,
			Description: sb.String(),
		})
	}

	return updates
}
