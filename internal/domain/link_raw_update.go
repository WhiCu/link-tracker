package domain

import (
	"fmt"
	"net/url"

	"github.com/go-faster/jx"
)

type RawLinkUpdate struct {
	ID          int64   `validate:"gt=0" json:"id"`
	URL         url.URL `validate:"required" json:"url"`
	Author      string  `validate:"required" json:"author"`
	Description string  `validate:"omitempty" json:"description"`
	TgChatIDs   []int64 `validate:"required,min=1,dive,gt=0" json:"tg_chat_ids"`
}

func NewRawLinkUpdate(id int64, u url.URL, author string, description string, tgChatIDs []int64) (RawLinkUpdate, error) {
	lu := RawLinkUpdate{
		ID:          id,
		URL:         u,
		Author:      author,
		Description: description,
		TgChatIDs:   tgChatIDs,
	}
	if err := Validate.Struct(lu); err != nil {
		return RawLinkUpdate{}, fmt.Errorf("validate raw link update: %w", err)
	}
	return lu, nil
}

func (lu RawLinkUpdate) MarshalJSON() ([]byte, error) {
	enc := jx.GetEncoder()
	defer jx.PutEncoder(enc)
	enc.ObjStart()
	{
		enc.FieldStart("id")
		enc.Int64(lu.ID)
	}
	{
		enc.FieldStart("url")
		enc.Str(lu.URL.String())
	}
	{
		enc.FieldStart("author")
		enc.Str(lu.Author)
	}
	{
		enc.FieldStart("description")
		enc.Str(lu.Description)
	}
	{
		enc.FieldStart("tg_chat_ids")
		enc.ArrStart()
		for _, id := range lu.TgChatIDs {
			enc.Int64(id)
		}
		enc.ArrEnd()
	}
	enc.ObjEnd()
	return enc.Bytes(), nil
}

func (lu *RawLinkUpdate) UnmarshalJSON(data []byte) error {
	lu.TgChatIDs = lu.TgChatIDs[:0]
	iter := jx.DecodeBytes(data)
	if err := iter.Obj(func(d *jx.Decoder, key string) (err error) {
		switch key {
		case "id":
			lu.ID, err = d.Int64()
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
			lu.URL = *u
		case "author":
			lu.Author, err = d.Str()
			if err != nil {
				return fmt.Errorf("decode author: %w", err)
			}
		case "description":
			lu.Description, err = d.Str()
			if err != nil {
				return fmt.Errorf("decode description: %w", err)
			}
		case "tg_chat_ids":
			return d.Arr(func(d *jx.Decoder) error {
				id, idErr := d.Int64()
				if idErr != nil {
					return fmt.Errorf("decode tg_chat_id: %w", idErr)
				}
				lu.TgChatIDs = append(lu.TgChatIDs, id)
				return nil
			})
		default:
			return d.Skip()
		}
		return nil
	}); err != nil {
		return fmt.Errorf("unmarshal raw link update: %w", err)
	}
	return nil
}
