package domain

import (
	"fmt"
	"net/url"

	"github.com/go-faster/jx"
	"github.com/go-playground/validator/v10"
)

func init() {
	if err := Validate.RegisterValidation("priority_level", func(fl validator.FieldLevel) bool {
		level := fl.Field().String()
		_, exists := validPriorityTypes[level]
		return exists
	}); err != nil {
		panic(fmt.Errorf("register priority validation: %w", err))
	}
}

type Priority struct {
	Level string `validate:"required,priority_level" json:"level"`
}

var (
	HighPriority   = Priority{Level: "HIGH"}
	MediumPriority = Priority{Level: "MEDIUM"}
	LowPriority    = Priority{Level: "LOW"}

	validPriorityTypes = map[string]Priority{
		"HIGH":   HighPriority,
		"MEDIUM": MediumPriority,
		"LOW":    LowPriority,
	}
)

func FromString(s string) (Priority, error) {
	if t, exists := validPriorityTypes[s]; exists {
		return t, nil
	}
	return Priority{}, fmt.Errorf("unknown priority: %s", s)
}

func (p Priority) MarshalJSON() ([]byte, error) {
	enc := jx.GetEncoder()
	defer jx.PutEncoder(enc)
	enc.Str(p.Level)
	return enc.Bytes(), nil
}

func (p *Priority) UnmarshalJSON(data []byte) error {
	iter := jx.DecodeBytes(data)

	str, err := iter.Str()
	if err != nil {
		return fmt.Errorf("priority must be a string: %w", err)
	}

	parsed, err := FromString(str)
	if err != nil {
		return err
	}

	*p = parsed
	return nil
}

type ProcessedLinkUpdate struct {
	ID          int64    `validate:"gt=0" json:"id"`
	URL         url.URL  `validate:"required" json:"url"`
	Priority    Priority `validate:"required" json:"priority"`
	Description string   `validate:"omitempty" json:"description"`
	TgChatIDs   []int64  `validate:"required,min=1,dive,gt=0" json:"tg_chat_ids"`
}

func NewProcessedLinkUpdate(id int64, u url.URL, priority Priority, description string, tgChatIDs []int64) (ProcessedLinkUpdate, error) {
	lu := ProcessedLinkUpdate{
		ID:          id,
		URL:         u,
		Priority:    priority,
		Description: description,
		TgChatIDs:   tgChatIDs,
	}
	if err := Validate.Struct(lu); err != nil {
		return ProcessedLinkUpdate{}, fmt.Errorf("validate processed link update: %w", err)
	}
	return lu, nil
}

func (lu ProcessedLinkUpdate) MarshalJSON() ([]byte, error) {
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
		enc.FieldStart("priority")
		priorityBytes, err := lu.Priority.MarshalJSON()
		if err != nil {
			return nil, fmt.Errorf("marshal priority: %w", err)
		}
		enc.Raw(priorityBytes)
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

func (lu *ProcessedLinkUpdate) UnmarshalJSON(data []byte) error {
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
		case "priority":
			raw, rawErr := d.Raw()
			if rawErr != nil {
				return fmt.Errorf("decode priority raw: %w", rawErr)
			}
			return lu.Priority.UnmarshalJSON(raw)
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
		return fmt.Errorf("unmarshal processed link update: %w", err)
	}
	return nil
}
