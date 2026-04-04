package github

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"time"
)

var githubRepoRegex = regexp.MustCompile(`^/([a-zA-Z0-9_.-]+)/([a-zA-Z0-9_.-]+?)(?:\.git)?/?$`)

func IsGithubURL(link url.URL) bool {
	return link.Host == "github.com" && githubRepoRegex.MatchString(link.Path)
}

func ParseGithubURL(link url.URL) (string, string, error) {
	matches := githubRepoRegex.FindStringSubmatch(link.Path)
	if matches == nil {
		return "", "", fmt.Errorf("invalid github repo URL: %q", link.String())
	}

	return matches[1], matches[2], nil
}

func (c *Client) Check(ctx context.Context, link url.URL, since time.Time) (Activities, error) {
	owner, repo, err := ParseGithubURL(link)
	if err != nil {
		return nil, err
	}

	return c.GetActivity(ctx, owner, repo, since)
}

func filterActivitiesSince(activities Activities, since time.Time) Activities {
	if since.IsZero() {
		return activities
	}

	filtered := make(Activities, 0, len(activities))
	for _, activity := range activities {
		if activity.Timestamp.After(since) {
			filtered = append(filtered, activity)
		}
	}

	return filtered
}
