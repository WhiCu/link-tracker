package domain

// LinkUpdate represents a notification about a link change, sent to the bot.
// type LinkUpdate struct {
// 	ID          int64   `validate:"gt=0" json:"id"`
// 	URL         url.URL `validate:"required" json:"url"`
// 	Author      string  `validate:"omitempty" json:"author"`
// 	Description string  `validate:"omitempty" json:"description"`
// 	TgChatIDs   []int64 `validate:"required,min=1,dive,gt=0" json:"tg_chat_ids"`
// }

// func NewLinkUpdate(id int64, url url.URL, author string, description string, tgChatIDs []int64) (LinkUpdate, error) {
// 	lu := LinkUpdate{
// 		ID:          id,
// 		URL:         url,
// 		Author:      author,
// 		Description: description,
// 		TgChatIDs:   tgChatIDs,
// 	}
// 	err := Validate.Struct(lu)
// 	if err != nil {
// 		return LinkUpdate{}, fmt.Errorf("validate link update: %w", err)
// 	}
// 	return lu, nil
// }

// func (lu LinkUpdate) MarshalJSON() ([]byte, error) {
// 	enc := jx.GetEncoder()
// 	enc.ObjStart()
// 	{
// 		enc.FieldStart("id")
// 		enc.Int64(lu.ID)
// 	}
// 	{
// 		enc.FieldStart("url")
// 		enc.Str(lu.URL.String())
// 	}
// 	{
// 		enc.FieldStart("author")
// 		enc.Str(lu.Author)
// 	}
// 	{
// 		enc.FieldStart("description")
// 		enc.Str(lu.Description)
// 	}
// 	{
// 		enc.FieldStart("tg_chat_ids")
// 		enc.ArrStart()
// 		for _, id := range lu.TgChatIDs {
// 			enc.Int64(id)
// 		}
// 		enc.ArrEnd()
// 	}
// 	enc.ObjEnd()
// 	return enc.Bytes(), nil
// }

// func (lu *LinkUpdate) UnmarshalJSON(data []byte) error {
// 	lu.TgChatIDs = lu.TgChatIDs[:0]
// 	iter := jx.DecodeBytes(data)
// 	if err := iter.Obj(func(d *jx.Decoder, key string) (err error) {
// 		switch key {
// 		case "id":
// 			lu.ID, err = d.Int64()
// 			if err != nil {
// 				return fmt.Errorf("decode id: %w", err)
// 			}
// 		case "url":
// 			v, vErr := d.Str()
// 			if vErr != nil {
// 				return fmt.Errorf("decode url: %w", vErr)
// 			}
// 			u, parseErr := url.Parse(v)
// 			if parseErr != nil {
// 				return fmt.Errorf("parse url: %w", parseErr)
// 			}
// 			lu.URL = *u
// 		case "author":
// 			lu.Author, err = d.Str()
// 			if err != nil {
// 				return fmt.Errorf("decode author: %w", err)
// 			}
// 		case "description":
// 			lu.Description, err = d.Str()
// 			if err != nil {
// 				return fmt.Errorf("decode description: %w", err)
// 			}
// 		case "tg_chat_ids":
// 			return d.Arr(func(d *jx.Decoder) error {
// 				id, idErr := d.Int64()
// 				if idErr != nil {
// 					return fmt.Errorf("decode tg_chat_id: %w", idErr)
// 				}
// 				lu.TgChatIDs = append(lu.TgChatIDs, id)
// 				return nil
// 			})
// 		default:
// 			return d.Skip()
// 		}
// 		return nil
// 	}); err != nil {
// 		return fmt.Errorf("unmarshal link update: %w", err)
// 	}
// 	return nil
// }
