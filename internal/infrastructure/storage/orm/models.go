package orm

import (
	"time"

	"github.com/uptrace/bun"
)

type Chat struct {
	bun.BaseModel `bun:"table:chats"`
	ID            int64     `bun:"id,pk"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	DeletedAt     time.Time `bun:"deleted_at,soft_delete,nullzero"`
}

var chatModel = (*Chat)(nil)

type Link struct {
	bun.BaseModel `bun:"table:links"`
	ID            int64     `bun:"id,pk,autoincrement"`
	URL           string    `bun:"url,notnull,unique"`
	LastCheckedAt time.Time `bun:"last_checked_at,nullzero,notnull,default:current_timestamp"`
}

type ChatLink struct {
	bun.BaseModel `bun:"table:chat_links"`
	ChatID        int64     `bun:"chat_id,pk,notnull"`
	LinkID        int64     `bun:"link_id,pk,notnull"`
	CreatedAt     time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

var chatLinkModel = (*ChatLink)(nil)

type LinkTag struct {
	bun.BaseModel `bun:"table:link_tags"`
	ChatID        int64  `bun:"chat_id,pk,notnull"`
	LinkID        int64  `bun:"link_id,pk,notnull"`
	Tag           string `bun:"tag,pk,notnull"`
}

var linkTagModel = (*LinkTag)(nil)

type LinkFilter struct {
	bun.BaseModel `bun:"table:link_filters"`
	ChatID        int64  `bun:"chat_id,pk,notnull"`
	LinkID        int64  `bun:"link_id,pk,notnull"`
	Filter        string `bun:"filter,pk,notnull"`
}

type outboxEvent struct {
	bun.BaseModel `bun:"table:outbox_events"`

	ID          int64      `bun:"id,pk,autoincrement"`
	Topic       string     `bun:"topic,notnull"`
	Payload     []byte     `bun:"payload,notnull"`
	CreatedAt   time.Time  `bun:"created_at,notnull,default:now()"`
	ProcessedAt *time.Time `bun:"processed_at"`
}
