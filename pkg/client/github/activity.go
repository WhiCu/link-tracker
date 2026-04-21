package github

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	previewLength  = 200
	continueString = "\n...ToBeContinued"
	dividerLength  = 10
)

type Activity struct {
	ID           int       `json:"id"`
	Timestamp    time.Time `json:"timestamp"`
	ActivityType string    `json:"activity_type"`
	OwnerName    string    `json:"owner_name"`
	HTMLURL      string    `json:"html_url"`
	Title        string    `json:"title"`
	Preview      string    `json:"preview"`
}

type Activities []Activity

func (as *Activities) LastActivityTime() time.Time {
	if as == nil || len(*as) == 0 {
		return time.Time{}
	}

	return (*as)[0].Timestamp.Local()
}

func (as *Activities) AddActivity(a Activity) {
	*as = append(*as, a)
}

func NewActivity(id int, title, ownerName, activityType, description, url string, timestamp time.Time) Activity {
	return Activity{
		ID:           id,
		Timestamp:    timestamp,
		ActivityType: activityType,
		OwnerName:    ownerName,
		HTMLURL:      url,
		Title:        title,
		Preview:      firstN(description, previewLength),
	}
}

func (c *Client) GetActivity(ctx context.Context, owner, repo string, since time.Time) (Activities, error) {
	pulls, err := c.GetPulls(ctx, owner, repo, since)
	if err != nil {
		return nil, err
	}

	issues, err := c.GetIssues(ctx, owner, repo, since)
	if err != nil {
		return nil, err
	}

	result := make(Activities, 0, len(pulls)+len(issues))
	for _, pull := range pulls {
		result.AddActivity(NewActivity(pull.ID, pull.Title, pull.User.Login, "pull_request", pull.Body, pull.HTMLURL, pull.CreatedAt))
	}

	for _, issue := range issues {
		if issue.PullRequest != nil {
			continue
		}
		result.AddActivity(NewActivity(issue.ID, issue.Title, issue.User.Login, "issue", issue.Body, issue.HTMLURL, issue.CreatedAt))
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp.After(result[j].Timestamp)
	})

	return filterActivitiesSince(result, since), nil
}

func (as *Activities) String() string {
	sb := &strings.Builder{}
	fmt.Fprintln(sb, "New GitHub activity:")
	if as == nil {
		return sb.String()
	}

	for _, a := range *as {
		fmt.Fprintln(sb, strings.Repeat("=", dividerLength))
		fmt.Fprintf(sb, "-\t[**%s**] %s\n", a.ActivityType, a.Title)
		fmt.Fprintf(sb, "\tlink: ```%s```\n", a.HTMLURL)
		fmt.Fprintf(sb, "\tuser: ||%s||\n", a.OwnerName)
		fmt.Fprintf(sb, "\tcreated: __%s__\n", a.Timestamp.Format(time.RFC1123))
		if a.Preview != "" {
			fmt.Fprintf(sb, "\tpreview: ```%s```\n", a.Preview)
		}
		fmt.Fprintln(sb, strings.Repeat("=", dividerLength))
	}

	return sb.String()
}

func firstN(value string, n int) string {
	r := []rune(strings.TrimSpace(value))
	if len(r) <= n {
		return value
	}

	return fmt.Sprintf("%s%s", string(r[:n-len(continueString)]), continueString)
}
