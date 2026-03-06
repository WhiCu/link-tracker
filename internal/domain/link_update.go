package domain

import "net/url"

type LinkUpdate struct {
	ID          int64
	URL         url.URL
	Description string
	TgChatIDs   []int64
}
