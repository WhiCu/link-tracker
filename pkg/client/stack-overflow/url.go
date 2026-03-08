package stackoverflow

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

var soQuestionRegex = regexp.MustCompile(`^/questions/(\d+)(?:/[^/]*)?/?$`)

func IsStackOverflowURL(link url.URL) bool {
	return link.Host == "stackoverflow.com" && soQuestionRegex.MatchString(link.Path)
}

// https://stackoverflow.com/questions/79883095/whats-the-fastest-and-most-reliable-way-to-aggregate-ipv4-addresses-into-cidrs
func ParseQuestionID(link url.URL) (int64, error) {
	matches := soQuestionRegex.FindStringSubmatch(link.Path)
	if matches == nil {
		return 0, fmt.Errorf("invalid stackoverflow question URL: %q", link.String())
	}

	return strconv.ParseInt(matches[1], 10, 64)
}

func (c *Client) Check(ctx context.Context, link url.URL, since time.Time) (*Wrapper[Answers, Answer], error) {
	id, err := ParseQuestionID(link)
	if err != nil {
		return nil, err
	}
	return c.GetAnswer(ctx, id, since)
}
