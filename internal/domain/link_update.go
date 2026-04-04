package domain

import "net/url"

// LinkUpdate represents a notification about a link change, sent to the bot.
type LinkUpdate struct {
	ID          int64
	URL         url.URL
	Description string
	TgChatIDs   []int64
}
