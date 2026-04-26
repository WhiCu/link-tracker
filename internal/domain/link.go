package domain

import (
	"fmt"
	"net/url"
	"time"
)

// Link represents a tracked link belonging to a chat.
type Link struct {
	ID            int64 `validate:"gt=0"`
	URL           url.URL
	Tags          []string `validate:"omitempty,dive,required"`
	Filters       []string `validate:"omitempty,dive,required"`
	LastCheckedAt time.Time
}

func NewLink(id int64, url url.URL, tags []string, filters []string, lastCheckedAt time.Time) (Link, error) {
	link := Link{
		ID:            id,
		URL:           url,
		Tags:          tags,
		Filters:       filters,
		LastCheckedAt: lastCheckedAt,
	}
	err := validate.Struct(link)
	if err != nil {
		return Link{}, fmt.Errorf("validate link: %w", err)
	}
	return link, nil
}

func (l *Link) UpdateLastCheckedAt(t time.Time) {
	l.LastCheckedAt = t
}
