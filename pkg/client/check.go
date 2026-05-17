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
	Author      string
	Description string
}

type CheckResult struct {
	Updated   bool
	UpdatedAt time.Time
	Preview   string
	Updates   []Update
}

type previewFormatter func(*strings.Builder, string)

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
		Updates:   GitHubActivitiesToUpdates(activities, c.local),
	}, nil
}

func GitHubActivitiesToUpdates(activities github.Activities, loc *time.Location) []Update {
	var updates []Update

	for _, a := range activities {
		updates = append(updates, Update{Author: a.OwnerName, Description: formatActivityDescription(
			"🔔⬜️⬛️ *New GitHub Activity*",
			a.Title,
			a.ActivityType,
			a.OwnerName,
			a.Timestamp.In(loc),
			a.Preview,
			"GitHub",
			a.HTMLURL,
			func(sb *strings.Builder, preview string) {
				fmt.Fprintf(sb, "_%s_\n", markdown.MarkdownV2Replacer(preview))
			},
		)})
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
		Preview:   "",
		Updates:   StackOverflowActivitiesToUpdates(activities, c.local),
	}, nil
}

func StackOverflowActivitiesToUpdates(activities stackoverflow.Activities, loc *time.Location) []Update {
	var updates []Update

	for _, a := range activities {
		updates = append(updates, Update{Author: a.OwnerName, Description: formatActivityDescription(
			"🔔🟧⬛️ *New Stack Overflow activity:*",
			a.QuestionTitle,
			a.ActivityType,
			a.OwnerName,
			a.Timestamp.In(loc),
			a.Preview,
			"Stack Overflow",
			a.HTMLURL,
			func(sb *strings.Builder, preview string) {
				fmt.Fprintf(sb, "*Preview*:\n```\n%s\n```\n", markdown.MarkdownV2Replacer(preview))
			},
		)})
	}

	return updates
}

func formatActivityDescription(
	header, title, activityType, ownerName string,
	timestamp time.Time,
	preview, sourceName, sourceURL string,
	renderPreview previewFormatter,
) string {
	sb := &strings.Builder{}
	fmt.Fprintln(sb, header)
	fmt.Fprintln(sb, "")
	fmt.Fprintf(sb, "*Title*: %s\n", markdown.MarkdownV2Replacer(title))
	fmt.Fprintf(sb, "🏷 %s · 👤 %s\n", markdown.MarkdownV2Replacer(activityType), markdown.MarkdownV2Replacer(ownerName))
	fmt.Fprintf(sb, "*Created*: %s\n", markdown.MarkdownV2Replacer(timestamp.Format(time.RFC1123)))
	if preview != "" {
		fmt.Fprintln(sb, "")
		renderPreview(sb, preview)
	}
	fmt.Fprintln(sb, "")
	fmt.Fprintf(sb, "[%s](%s)\n", sourceName, markdown.MarkdownV2Replacer(sourceURL))

	return sb.String()
}
