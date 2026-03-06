package github

import (
	"fmt"
	"net/url"
	"regexp"
)

var githubRepoRegex = regexp.MustCompile(`^/([a-zA-Z0-9_.-]+)/([a-zA-Z0-9_.-]+?)(?:\.git)?/?$`)

func IsGithubURL(link url.URL) bool {
	return link.Host == "github.com" && githubRepoRegex.MatchString(link.Path)
}

// https://github.com/bufbuild/protovalidate-go
func ParseGithubURL(link url.URL) (string, string, error) {
	matches := githubRepoRegex.FindStringSubmatch(link.Path)
	if matches == nil {
		return "", "", fmt.Errorf("invalid github repo URL: %q", link.String())
	}

	return matches[1], matches[2], nil
}
