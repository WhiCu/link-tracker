package domain

import (
	"fmt"
	"net/url"
	"time"

	"github.com/go-faster/jx"
)

// Link represents a tracked link belonging to a chat.
type Link struct {
	ID            int64 `validate:"gt=0"`
	URL           url.URL
	Tags          []string `validate:"omitempty,dive,required"`
	Filters       []string `validate:"omitempty,dive,required"`
	LastCheckedAt time.Time
}

func (l Link) MarshalJSON() ([]byte, error) {
	enc := jx.GetEncoder()
	enc.ObjStart()
	{
		enc.FieldStart("id")
		enc.Int64(l.ID)
	}
	{
		enc.FieldStart("url")
		enc.Str(l.URL.String())
	}
	{
		enc.FieldStart("tags")
		enc.ArrStart()
		for _, tag := range l.Tags {
			enc.Str(tag)
		}
		enc.ArrEnd()
	}
	{
		enc.FieldStart("filters")
		enc.ArrStart()
		for _, filter := range l.Filters {
			enc.Str(filter)
		}
		enc.ArrEnd()
	}
	{
		enc.FieldStart("last_checked_at")
		enc.Str(l.LastCheckedAt.Format(time.RFC3339))
	}
	enc.ObjEnd()

	return enc.Bytes(), nil
}

func (l *Link) UnmarshalJSON(data []byte) error {
	l.Tags = l.Tags[:0]
	l.Filters = l.Filters[:0]
	iter := jx.DecodeBytes(data)

	return iter.Obj(func(d *jx.Decoder, key string) (err error) {
		switch key {
		case "id":
			l.ID, err = d.Int64()
			return err
		case "url":
			s, err := d.Str()
			if err != nil {
				return err
			}
			u, err := url.Parse(s)
			if err != nil {
				return err
			}
			l.URL = *u
		case "tags":
			return d.Arr(func(d *jx.Decoder) error {
				s, err := d.Str()
				if err != nil {
					return err
				}
				l.Tags = append(l.Tags, s)
				return nil
			})
		case "filters":
			return d.Arr(func(d *jx.Decoder) error {
				s, err := d.Str()
				if err != nil {
					return err
				}
				l.Filters = append(l.Filters, s)
				return nil
			})
		case "last_checked_at":
			s, err := d.Str()
			if err != nil {
				return err
			}
			l.LastCheckedAt, err = time.Parse(time.RFC3339, s)
			if err != nil {
				return err
			}
			return nil
		}
		return nil
	})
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
