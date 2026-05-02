package domain

import (
	"fmt"
	"net/url"

	"github.com/go-faster/jx"
)

// LinkUpdate represents a notification about a link change, sent to the bot.
type LinkUpdate struct {
	ID          int64   `validate:"gt=0" json:"id"`
	URL         url.URL `validate:"required" json:"url"`
	Description string  `validate:"omitempty" json:"description"`
	TgChatIDs   []int64 `validate:"required,min=1,dive,gt=0" json:"tg_chat_ids"`
}

func (lu LinkUpdate) MarshalJSON() ([]byte, error) {
	enc := jx.GetEncoder()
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

func (lu *LinkUpdate) UnmarshalJSON(data []byte) error {
	iter := jx.DecodeBytes(data)
	return iter.Obj(func(d *jx.Decoder, key string) (err error) {
		switch key {
		case "id":
			lu.ID, err = d.Int64()
			return err
		case "url":
			v, err := d.Str()
			if err != nil {
				return err
			}
			u, err := url.Parse(v)
			if err != nil {
				return err
			}
			lu.URL = *u
			return nil
		case "description":
			lu.Description, err = d.Str()
			return err
		case "tg_chat_ids":
			return d.Arr(func(d *jx.Decoder) error {
				id, err := d.Int64()
				if err != nil {
					return err
				}
				lu.TgChatIDs = append(lu.TgChatIDs, id)
				return nil
			})
		}
		return d.Skip()
	})
}

func NewLinkUpdate(id int64, url url.URL, description string, tgChatIDs []int64) (LinkUpdate, error) {
	lu := LinkUpdate{
		ID:          id,
		URL:         url,
		Description: description,
		TgChatIDs:   tgChatIDs,
	}
	err := validate.Struct(lu)
	if err != nil {
		return LinkUpdate{}, fmt.Errorf("validate link update: %w", err)
	}
	return lu, nil
}
