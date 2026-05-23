package domain

import (
	"fmt"
	"net/url"
	"time"

	"github.com/go-faster/jx"
)

// Link represents a tracked link belonging to a chat.
type Link struct {
	ID            int64     `validate:"gt=0" json:"id"`
	URL           url.URL   `validate:"required" json:"url"`
	Tags          []string  `validate:"omitempty,dive,required" json:"tags"`
	Filters       []string  `validate:"omitempty,dive,required" json:"filters"`
	LastCheckedAt time.Time `json:"last_checked_at"`
}

func NewLink(id int64, url url.URL, tags []string, filters []string, lastCheckedAt time.Time) (Link, error) {
	link := Link{
		ID:            id,
		URL:           url,
		Tags:          tags,
		Filters:       filters,
		LastCheckedAt: lastCheckedAt,
	}
	err := Validate.Struct(link)
	if err != nil {
		return Link{}, fmt.Errorf("validate link: %w", err)
	}
	return link, nil
}

func (l Link) MarshalJSON() ([]byte, error) {
	enc := jx.GetEncoder()
	defer jx.PutEncoder(enc)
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

	if err := iter.Obj(func(d *jx.Decoder, key string) (err error) {
		switch key {
		case "id":
			l.ID, err = d.Int64()
			if err != nil {
				return fmt.Errorf("decode id: %w", err)
			}
		case "url":
			s, sErr := d.Str()
			if sErr != nil {
				return fmt.Errorf("decode url: %w", sErr)
			}
			u, parseErr := url.Parse(s)
			if parseErr != nil {
				return fmt.Errorf("parse url: %w", parseErr)
			}
			l.URL = *u
		case "tags":
			return d.Arr(func(d *jx.Decoder) error {
				s, sErr := d.Str()
				if sErr != nil {
					return fmt.Errorf("decode tag: %w", sErr)
				}
				l.Tags = append(l.Tags, s)
				return nil
			})
		case "filters":
			return d.Arr(func(d *jx.Decoder) error {
				s, sErr := d.Str()
				if sErr != nil {
					return fmt.Errorf("decode filter: %w", sErr)
				}
				l.Filters = append(l.Filters, s)
				return nil
			})
		case "last_checked_at":
			s, sErr := d.Str()
			if sErr != nil {
				return fmt.Errorf("decode last_checked_at: %w", sErr)
			}
			l.LastCheckedAt, err = time.Parse(time.RFC3339, s)
			if err != nil {
				return fmt.Errorf("parse time: %w", err)
			}
		default:
			return d.Skip()
		}
		return nil
	}); err != nil {
		return fmt.Errorf("unmarshal link: %w", err)
	}
	return nil
}

func (l *Link) UpdateLastCheckedAt(t time.Time) {
	l.LastCheckedAt = t
}
