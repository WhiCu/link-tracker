package domain

import (
	"fmt"
	"net/url"
)

// LinkUpdate represents a notification about a link change, sent to the bot.
type LinkUpdate struct {
	ID          int64 `validate:"gt=0"`
	URL         url.URL
	Description string  `validate:"omitempty"`
	TgChatIDs   []int64 `validate:"required,min=1,dive,gt=0"`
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
