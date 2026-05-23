package stackoverflow

import (
	"fmt"
	"html"
	"strings"
	"time"
)

const (
	dividerLength = 10
)

type Activity struct {
	ID            int       `json:"id"`
	Timestamp     time.Time `json:"timestamp"`
	ActivityType  string    `json:"activity_type"`
	OwnerName     string    `json:"owner_name"`
	QuestionTitle string    `json:"question_title"`
	HTMLURL       string    `json:"html_url"`
	Preview       string    `json:"preview"`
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

func NewActivity(
	id int,
	questionTitle, ownerName, activityType string,
	description string,
	link string,
	timestamp time.Time) Activity {
	questionTitle = html.UnescapeString(questionTitle)
	ownerName = html.UnescapeString(ownerName)
	description = html.UnescapeString(description)
	return Activity{
		ID:            id,
		QuestionTitle: questionTitle,
		OwnerName:     ownerName,
		ActivityType:  activityType,
		Preview:       description,
		Timestamp:     timestamp,
		HTMLURL:       link,
	}
}

func (as *Activities) String() string {
	sb := &strings.Builder{}
	fmt.Fprintln(sb, "New Stack Overflow activity:")
	if as == nil {
		return sb.String()
	}

	for _, a := range *as {
		fmt.Fprintln(sb, strings.Repeat("=", dividerLength))
		fmt.Fprintf(sb, "-\t[**%s**] %s\n", a.ActivityType, a.QuestionTitle)
		fmt.Fprintf(sb, "\tuser: ||%s||\n", a.OwnerName)
		fmt.Fprintf(sb, "\tcreated: __%s__\n", a.Timestamp.Format(time.RFC1123))
		if a.Preview != "" {
			fmt.Fprintf(sb, "\tpreview: ```%s```\n", a.Preview)
		}
		fmt.Fprintln(sb, strings.Repeat("=", dividerLength))
	}

	return sb.String()
}
