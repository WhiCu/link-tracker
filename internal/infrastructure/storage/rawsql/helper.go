package rawsql

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/rawsql/pg"
)

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

func parseURL(raw string) (url.URL, error) {
	parsedURL, err := url.Parse(raw)
	if err != nil {
		return url.URL{}, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return *parsedURL, nil
}

func wrapStorageInternal(err error) error {
	return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
}

func createChat(ctx context.Context, q *pg.Queries, chatID int64) error {
	res, err := q.CreateChat(ctx, chatID)
	if err != nil {
		return wrapStorageInternal(err)
	}
	rows := res.RowsAffected()
	if rows == 0 {
		return srgerror.ErrChatAlreadyExists
	}

	return nil
}

func deleteChat(ctx context.Context, q *pg.Queries, chatID int64) error {
	res, err := q.DeleteChat(ctx, chatID)
	if err != nil {
		return wrapStorageInternal(err)
	}
	if res.RowsAffected() == 0 {
		return srgerror.ErrChatNotFound
	}

	return nil
}

func chatExists(ctx context.Context, q *pg.Queries, chatID int64) (bool, error) {
	exists, err := q.ChatExists(ctx, chatID)
	if err != nil {
		return false, wrapStorageInternal(err)
	}

	return exists, nil
}

func getLinksByChat(ctx context.Context, q *pg.Queries, chatID int64) ([]pg.GetLinksByChatRow, error) {
	rows, err := q.GetLinksByChat(ctx, chatID)
	if err != nil {
		return nil, wrapStorageInternal(err)
	}

	return rows, nil
}

func getLinkByURL(ctx context.Context, q *pg.Queries, linkURL string) (pg.Link, error) {
	link, err := q.GetLinkByURL(ctx, linkURL)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pg.Link{}, srgerror.ErrLinkNotFound
		}
		return pg.Link{}, wrapStorageInternal(err)
	}

	return link, nil
}

func upsertLink(ctx context.Context, q *pg.Queries, linkURL string) (pg.Link, error) {
	link, err := q.UpsertLink(ctx, linkURL)
	if err != nil {
		return pg.Link{}, wrapStorageInternal(err)
	}

	return link, nil
}

func createChatLink(ctx context.Context, q *pg.Queries, chatID, linkID int64) error {
	err := q.CreateChatLink(ctx, pg.CreateChatLinkParams{ChatID: chatID, LinkID: linkID})
	if err != nil {
		if isUniqueViolation(err) {
			return srgerror.ErrLinkAlreadyExists
		}
		return wrapStorageInternal(err)
	}

	return nil
}

func chatLinkExists(ctx context.Context, q *pg.Queries, chatID, linkID int64) (bool, error) {
	exists, err := q.ChatLinkExists(ctx, pg.ChatLinkExistsParams{ChatID: chatID, LinkID: linkID})
	if err != nil {
		return false, wrapStorageInternal(err)
	}

	return exists, nil
}

func deleteChatLink(ctx context.Context, q *pg.Queries, chatID, linkID int64) error {
	err := q.DeleteChatLink(ctx, pg.DeleteChatLinkParams{ChatID: chatID, LinkID: linkID})
	if err != nil {
		return wrapStorageInternal(err)
	}

	return nil
}

func createLinkTag(ctx context.Context, q *pg.Queries, chatID, linkID int64, tag string) error {
	err := q.CreateLinkTag(ctx, pg.CreateLinkTagParams{ChatID: chatID, LinkID: linkID, Tag: tag})
	if err != nil {
		if isUniqueViolation(err) {
			return srgerror.ErrTagAlreadyExists
		}
		return wrapStorageInternal(err)
	}

	return nil
}

func deleteLinkTag(ctx context.Context, q *pg.Queries, chatID, linkID int64, tag string) error {
	res, err := q.DeleteLinkTag(ctx, pg.DeleteLinkTagParams{ChatID: chatID, LinkID: linkID, Tag: tag})
	if err != nil {
		return wrapStorageInternal(err)
	}
	if res.RowsAffected() == 0 {
		return srgerror.ErrTagNotFound
	}

	return nil
}

func getChatLinksPage(ctx context.Context, q *pg.Queries, limit int, lastChatID, lastLinkID int64) ([]pg.GetChatLinksPageRow, error) {
	rows, err := q.GetChatLinksPage(ctx, pg.GetChatLinksPageParams{
		Limit:    int32(limit),
		ChatID:   lastChatID,
		ChatID_2: lastLinkID,
	})
	if err != nil {
		return nil, wrapStorageInternal(err)
	}

	return rows, nil
}

func updateLinkLastChecked(ctx context.Context, q *pg.Queries, linkURL string) error {
	res, err := q.UpdateLinkLastChecked(ctx, linkURL)
	if err != nil {
		return wrapStorageInternal(err)
	}
	if res.RowsAffected() == 0 {
		return srgerror.ErrLinkNotFound
	}

	return nil
}
