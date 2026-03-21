package orm

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"
)

type Query struct {
	db bun.IDB
}

func newQuery(db bun.IDB) *Query {
	return &Query{db: db}
}

func (q *Query) WithTx(db bun.IDB) *Query {
	return &Query{db: db}
}

type ChatLinkRow struct {
	ChatID        int64     `bun:"chat_id"`
	ID            int64     `bun:"id"`
	URL           string    `bun:"url"`
	LastCheckedAt time.Time `bun:"last_checked_at"`
	Tags          []string  `bun:"tags,array"`
	Filters       []string  `bun:"filters,array"`
}

type LinkRow struct {
	ID            int64     `bun:"id"`
	URL           string    `bun:"url"`
	LastCheckedAt time.Time `bun:"last_checked_at"`
	Tags          []string  `bun:"tags,array"`
	Filters       []string  `bun:"filters,array"`
}

// =======================
// CHATS
// =======================

func (q *Query) createChat(ctx context.Context, chatID int64) error {
	chat := &Chat{ID: chatID}
	_, err := q.db.NewInsert().
		Model(chat).
		Exec(ctx)
	if err != nil {
		if isUniqueViolation(err) {
			return srgerror.ErrChatAlreadyExists
		}
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return nil
}

func (q *Query) deleteChat(ctx context.Context, chatID int64) error {
	res, err := q.db.NewDelete().
		Model(chatModel).
		Where("id = ?", chatID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return srgerror.ErrChatNotFound
	}
	return nil
}

func (q *Query) chatExists(ctx context.Context, chatID int64) (bool, error) {
	exists, err := q.db.NewSelect().
		Model(chatModel).
		Where("id = ?", chatID).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return exists, nil
}

// =======================
// LINKS
// =======================

func (q *Query) getLinkByURL(ctx context.Context, linkURL string) (*Link, error) {
	link := &Link{}
	err := q.db.NewSelect().
		Model(link).
		Where("url = ?", linkURL).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, srgerror.ErrLinkNotFound
		}
		return nil, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return link, nil
}

func (q *Query) getLinksByChat(ctx context.Context, chatID int64) ([]LinkRow, error) {
	var rows []LinkRow
	err := q.db.NewSelect().
		TableExpr("links AS link").
		ColumnExpr("link.id, link.url, link.last_checked_at").
		ColumnExpr("COALESCE(array_agg(DISTINCT lt.tag) FILTER (WHERE lt.tag IS NOT NULL), '{}') AS tags").
		ColumnExpr("COALESCE(array_agg(DISTINCT lf.filter) FILTER (WHERE lf.filter IS NOT NULL), '{}') AS filters").
		Join("JOIN chat_links AS cl ON cl.link_id = link.id").
		Join("LEFT JOIN link_tags AS lt ON lt.link_id = link.id AND lt.chat_id = cl.chat_id").
		Join("LEFT JOIN link_filters AS lf ON lf.link_id = link.id AND lf.chat_id = cl.chat_id").
		Where("cl.chat_id = ?", chatID).
		GroupExpr("link.id, link.url, link.last_checked_at").
		OrderExpr("link.id ASC").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return rows, nil
}

func (q *Query) getChatLinksPage(ctx context.Context, limit int, lastChatID, lastLinkID int64) ([]ChatLinkRow, error) {
	var rows []ChatLinkRow
	err := q.db.NewSelect().
		TableExpr("links AS link").
		ColumnExpr("cl.chat_id, link.id, link.url, link.last_checked_at").
		ColumnExpr("COALESCE(array_agg(DISTINCT lt.tag) FILTER (WHERE lt.tag IS NOT NULL), '{}') AS tags").
		ColumnExpr("COALESCE(array_agg(DISTINCT lf.filter) FILTER (WHERE lf.filter IS NOT NULL), '{}') AS filters").
		Join("JOIN chat_links AS cl ON cl.link_id = link.id").
		Join("JOIN chats AS c ON c.id = cl.chat_id").
		Join("LEFT JOIN link_tags AS lt ON lt.link_id = link.id AND lt.chat_id = cl.chat_id").
		Join("LEFT JOIN link_filters AS lf ON lf.link_id = link.id AND lf.chat_id = cl.chat_id").
		Where("c.deleted_at IS NULL").
		Where("(cl.chat_id, link.id) > (?, ?)", lastChatID, lastLinkID).
		GroupExpr("cl.chat_id, link.id, link.url, link.last_checked_at").
		OrderExpr("cl.chat_id ASC, link.id ASC").
		Limit(limit).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return rows, nil
}
func (q *Query) upsertLink(ctx context.Context, linkURL string) (*Link, error) {
	link := &Link{URL: linkURL}
	_, err := q.db.NewInsert().
		Model(link).
		On("CONFLICT (url) DO UPDATE SET url = EXCLUDED.url").
		Returning("*").
		Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return link, nil
}

func (q *Query) updateLinkLastChecked(ctx context.Context, linkURL string) error {
	res, err := q.db.NewUpdate().
		TableExpr("links AS link").
		Set("last_checked_at = NOW()").
		Where("link.url = ?", linkURL).
		Where("EXISTS (SELECT 1 FROM chat_links AS cl JOIN chats AS c ON c.id = cl.chat_id WHERE cl.link_id = link.id AND c.deleted_at IS NULL)").
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return srgerror.ErrLinkNotFound
	}
	return nil
}

// =======================
// CHAT LINKS
// =======================

func (q *Query) createChatLink(ctx context.Context, chatID, linkID int64) error {
	chatLink := &ChatLink{ChatID: chatID, LinkID: linkID}
	_, err := q.db.NewInsert().
		Model(chatLink).
		Exec(ctx)
	if err != nil {
		if isUniqueViolation(err) {
			return srgerror.ErrLinkAlreadyExists
		}
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return nil
}

func (q *Query) deleteChatLink(ctx context.Context, chatID, linkID int64) error {
	res, err := q.db.NewDelete().
		Model(chatLinkModel).
		Where("chat_id = ? AND link_id = ?", chatID, linkID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return srgerror.ErrLinkNotFound
	}
	return nil
}

func (q *Query) chatLinkExists(ctx context.Context, chatID, linkID int64) (bool, error) {
	exists, err := q.db.NewSelect().
		Model(chatLinkModel).
		Where("chat_id = ? AND link_id = ?", chatID, linkID).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return exists, nil
}

// =======================
// LINK TAGS
// =======================

func (q *Query) getTagsByChatLink(ctx context.Context, chatID, linkID int64) ([]LinkTag, error) {
	var tags []LinkTag
	err := q.db.NewSelect().
		Model(&tags).
		Where("chat_id = ? AND link_id = ?", chatID, linkID).
		Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return tags, nil
}

func (q *Query) createLinkTag(ctx context.Context, chatID, linkID int64, tag string) error {
	lt := &LinkTag{ChatID: chatID, LinkID: linkID, Tag: tag}
	_, err := q.db.NewInsert().
		Model(lt).
		Exec(ctx)
	if err != nil {
		if isUniqueViolation(err) {
			return srgerror.ErrTagAlreadyExists
		}
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return nil
}

func (q *Query) deleteLinkTag(ctx context.Context, chatID, linkID int64, tag string) error {
	res, err := q.db.NewDelete().
		Model(linkTagModel).
		Where("chat_id = ? AND link_id = ? AND tag = ?", chatID, linkID, tag).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return srgerror.ErrTagNotFound
	}
	return nil
}

func (q *Query) deleteAllLinkTags(ctx context.Context, chatID, linkID int64) error {
	_, err := q.db.NewDelete().
		Model(linkTagModel).
		Where("chat_id = ? AND link_id = ?", chatID, linkID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return nil
}

// =======================
// LINK FILTERS
// =======================

func (q *Query) getFiltersByChatLink(ctx context.Context, chatID, linkID int64) ([]LinkFilter, error) {
	var filters []LinkFilter
	err := q.db.NewSelect().
		Model(&filters).
		Where("chat_id = ? AND link_id = ?", chatID, linkID).
		Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return filters, nil
}

func (q *Query) createLinkFilter(ctx context.Context, chatID, linkID int64, filter string) error {
	lf := &LinkFilter{ChatID: chatID, LinkID: linkID, Filter: filter}
	_, err := q.db.NewInsert().
		Model(lf).
		Exec(ctx)
	if err != nil {
		if isUniqueViolation(err) {
			return srgerror.ErrFilterAlreadyExists
		}
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return nil
}

func (q *Query) deleteLinkFilter(ctx context.Context, chatID, linkID int64, filter string) error {
	res, err := q.db.NewDelete().
		Model(linkFilterModel).
		Where("chat_id = ? AND link_id = ? AND filter = ?", chatID, linkID, filter).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return srgerror.ErrFilterNotFound
	}
	return nil
}

func (q *Query) deleteAllLinkFilters(ctx context.Context, chatID, linkID int64) error {
	_, err := q.db.NewDelete().
		Model(linkFilterModel).
		Where("chat_id = ? AND link_id = ?", chatID, linkID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return nil
}
