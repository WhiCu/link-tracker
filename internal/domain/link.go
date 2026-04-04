package domain

import (
	"net/url"
	"time"
)

// Link represents a tracked link belonging to a chat.
type Link struct {
	ID            int64
	URL           url.URL
	Tags          []string
	Filters       []string
	LastCheckedAt time.Time
}
