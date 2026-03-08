package domain

import (
	"net/url"
	"time"
)

type Link struct {
	ID            int64
	URL           url.URL
	Tags          []string
	Filters       []string
	LastCheckedAt time.Time
}
