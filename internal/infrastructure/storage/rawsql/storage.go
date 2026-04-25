package rawsql

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain/outbox"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/rawsql/pg"
	"go.uber.org/fx"
)

// Storage implementation of [service.Storage]
type Storage struct {
	db      *pgxpool.Pool
	queries *pg.Queries
	log     *slog.Logger
}

var _ service.Storage = (*Storage)(nil)
var _ service.SchedulerStorage = (*Storage)(nil)
var _ service.OutboxStorage = (*Storage)(nil)

func NewStorage(cfg config.StorageConfig, log *slog.Logger, lc fx.Lifecycle) (*Storage, error) {
	connCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	connCfg.MaxConns = int32(cfg.MaxOpenConns)
	connCfg.MinConns = int32(cfg.MaxIdleConns)
	connCfg.MaxConnLifetime = cfg.ConnMaxLifetime
	connCfg.MaxConnIdleTime = cfg.ConnMaxIdleTime

	s := &Storage{log: log}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			db, openErr := pgxpool.NewWithConfig(ctx, connCfg)
			if openErr != nil {
				return fmt.Errorf("create database pool: %w", openErr)
			}

			queries := pg.New(db)
			if pingErr := db.Ping(ctx); pingErr != nil {
				db.Close()
				return fmt.Errorf("ping database: %w", pingErr)
			}

			s.db = db
			s.queries = queries
			log.Info("storage connected", slog.String("host", cfg.Host), slog.String("port", cfg.Port))
			return nil
		},
		OnStop: func(_ context.Context) error {
			log.Info("storage disconnecting")
			if s.db != nil {
				s.db.Close()
			}
			return nil
		},
	})

	return s, nil
}

// AddChat implements [service.Storage].
func (s *Storage) AddChat(ctx context.Context, chatID int64) error {
	s.log.DebugContext(ctx, "storage add chat", slog.Int64("chat_id", chatID))
	return createChat(ctx, s.queries, chatID)
}

// RemoveChat implements [service.Storage].
func (s *Storage) RemoveChat(ctx context.Context, chatID int64) error {
	s.log.DebugContext(ctx, "storage remove chat", slog.Int64("chat_id", chatID))
	return deleteChat(ctx, s.queries, chatID)
}

// ChatExists implements [service.Storage].
func (s *Storage) ChatExists(ctx context.Context, chatID int64) (bool, error) {
	s.log.DebugContext(ctx, "storage chat exists", slog.Int64("chat_id", chatID))
	return chatExists(ctx, s.queries, chatID)
}

// GetLinks implements [service.Storage].
func (s *Storage) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	s.log.DebugContext(ctx, "storage get links", slog.Int64("chat_id", chatID))
	exists, err := chatExists(ctx, s.queries, chatID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, srgerror.ErrChatNotFound
	}

	dbLinks, err := getLinksByChat(ctx, s.queries, chatID)
	if err != nil {
		return nil, err
	}

	result := make([]domain.Link, 0, len(dbLinks))
	for _, dbLink := range dbLinks {
		parsedURL, parseErr := parseURL(dbLink.Url)
		if parseErr != nil {
			return nil, parseErr
		}
		result = append(result, domain.Link{
			ID:            dbLink.ID,
			URL:           parsedURL,
			Tags:          dbLink.Tags,
			Filters:       dbLink.Filters,
			LastCheckedAt: dbLink.LastCheckedAt.Time,
		})
	}

	return result, nil
}

// AddLink implements [service.Storage].
func (s *Storage) AddLink(ctx context.Context, chatID int64, link domain.Link) (*domain.Link, error) {
	s.log.DebugContext(ctx, "storage add link",
		slog.Int64("chat_id", chatID),
		slog.String("url", link.URL.String()),
		slog.Int("tags_count", len(link.Tags)),
		slog.Int("filters_count", len(link.Filters)),
	)

	var result *domain.Link

	err := s.runInTx(ctx, func(ctx context.Context, tx pgx.Tx, q *pg.Queries) error {
		exists, err := chatExists(ctx, q, chatID)
		if err != nil {
			return err
		}
		if !exists {
			return srgerror.ErrChatNotFound
		}

		dbLink, err := upsertLink(ctx, q, link.URL.String())
		if err != nil {
			return err
		}

		err = createChatLink(ctx, q, chatID, dbLink.ID)
		if err != nil {
			return err
		}

		if err = insertLinkMetaBatch(ctx, tx, chatID, dbLink.ID, link.Tags, link.Filters); err != nil {
			return wrapStorageInternal(err)
		}

		parsedURL, err := parseURL(dbLink.Url)
		if err != nil {
			return err
		}
		result = &domain.Link{
			ID:            dbLink.ID,
			URL:           parsedURL,
			Tags:          link.Tags,
			Filters:       link.Filters,
			LastCheckedAt: dbLink.LastCheckedAt.Time,
		}

		return nil
	})

	return result, err
}

// RemoveLink implements [service.Storage].
func (s *Storage) RemoveLink(ctx context.Context, chatID int64, linkURL url.URL) (*domain.Link, error) {
	s.log.DebugContext(ctx, "storage remove link",
		slog.Int64("chat_id", chatID),
		slog.String("url", linkURL.String()),
	)

	var result *domain.Link

	err := s.runInTx(ctx, func(ctx context.Context, _ pgx.Tx, q *pg.Queries) error {
		dbLink, err := getLinkByURL(ctx, q, linkURL.String())
		if err != nil {
			return err
		}

		exists, err := chatLinkExists(ctx, q, chatID, dbLink.ID)
		if err != nil {
			return err
		}
		if !exists {
			return srgerror.ErrLinkNotFound
		}

		if err = deleteChatLink(ctx, q, chatID, dbLink.ID); err != nil {
			return err
		}

		parsedURL, err := parseURL(dbLink.Url)
		if err != nil {
			return err
		}
		result = &domain.Link{
			ID:            dbLink.ID,
			URL:           parsedURL,
			LastCheckedAt: dbLink.LastCheckedAt.Time,
		}
		return nil
	})

	return result, err
}

// AddLinkTag implements [service.SchedulerStorage].
func (s *Storage) AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	return s.mutateLinkTag(ctx, "add", chatID, linkURL, tag, createLinkTag)
}

// RemoveLinkTag implements [service.SchedulerStorage].
func (s *Storage) RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	return s.mutateLinkTag(ctx, "remove", chatID, linkURL, tag, deleteLinkTag)
}

// GetLinksToCheck implements [service.SchedulerStorage].
func (s *Storage) GetLinksToCheck(ctx context.Context, pageSize int, fn func(chatLinks map[int64][]domain.Link) error) error {
	s.log.DebugContext(ctx, "storage get links to check", slog.Int("page_size", pageSize))

	var lastChatID, lastLinkID int64
	limit := pageSize

	for {
		rows, err := getChatLinksPage(ctx, s.queries, limit, lastChatID, lastLinkID)
		if err != nil {
			return err
		}

		if len(rows) == 0 {
			break
		}

		result := make(map[int64][]domain.Link)

		for _, row := range rows {
			parsedURL, parseErr := parseURL(row.Url)
			if parseErr != nil {
				return parseErr
			}

			result[row.ChatID] = append(result[row.ChatID], domain.Link{
				ID:            row.ID,
				URL:           parsedURL,
				Tags:          row.Tags,
				Filters:       row.Filters,
				LastCheckedAt: row.LastCheckedAt.Time,
			})
		}

		if fnErr := fn(result); fnErr != nil {
			return fnErr
		}

		last := rows[len(rows)-1]
		lastChatID = last.ChatID
		lastLinkID = last.ID

		if len(rows) < limit {
			break
		}
	}

	return nil
}

// UpdateLinkLastChecked implements [service.SchedulerStorage].
func (s *Storage) UpdateLinkLastChecked(ctx context.Context, linkURL url.URL) error {
	s.log.DebugContext(ctx, "storage update link last checked", slog.String("url", linkURL.String()))
	q := s.getQueries(ctx)
	return updateLinkLastChecked(ctx, q, linkURL.String())
}

func (s *Storage) runInTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx, q *pg.Queries) error) (err error) {
	s.log.DebugContext(ctx, "storage transaction begin")

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	defer func() {
		if err != nil {
			s.log.DebugContext(ctx, "storage transaction rollback", slog.Any("error", err))
			if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
		}
	}()

	q := s.queries.WithTx(tx)

	if err = fn(ctx, tx, q); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}

	s.log.DebugContext(ctx, "storage transaction commit")

	return nil
}

func (s *Storage) mutateLinkTag(
	ctx context.Context,
	operation string,
	chatID int64,
	linkURL url.URL,
	tag string,
	apply func(context.Context, *pg.Queries, int64, int64, string) error,
) error {
	urlStr := linkURL.String()
	s.log.DebugContext(ctx, "storage "+operation+" link tag",
		slog.Int64("chat_id", chatID),
		slog.String("url", urlStr),
		slog.String("tag", tag),
	)

	s.log.DebugContext(ctx, "storage "+operation+" link tag: lookup link by url", slog.String("url", urlStr))
	dbLink, err := getLinkByURL(ctx, s.queries, urlStr)
	if err != nil {
		s.log.ErrorContext(ctx, "storage "+operation+" link tag: lookup link failed",
			slog.String("url", urlStr),
			slog.Any("error", err),
		)
		return err
	}
	s.log.DebugContext(ctx, "storage "+operation+" link tag: link resolved",
		slog.Int64("link_id", dbLink.ID),
		slog.String("resolved_url", dbLink.Url),
	)

	s.log.DebugContext(ctx, "storage "+operation+" link tag: check chat-link relation",
		slog.Int64("chat_id", chatID),
		slog.Int64("link_id", dbLink.ID),
	)
	exists, err := chatLinkExists(ctx, s.queries, chatID, dbLink.ID)
	if err != nil {
		s.log.ErrorContext(ctx, "storage "+operation+" link tag: chat-link check failed",
			slog.Int64("chat_id", chatID),
			slog.Int64("link_id", dbLink.ID),
			slog.Any("error", err),
		)
		return err
	}
	if !exists {
		s.log.DebugContext(ctx, "storage "+operation+" link tag: chat-link relation not found",
			slog.Int64("chat_id", chatID),
			slog.Int64("link_id", dbLink.ID),
		)
		return srgerror.ErrLinkNotFound
	}

	stage := "create tag"
	if operation == "remove" {
		stage = "delete tag"
	}

	s.log.DebugContext(ctx, "storage "+operation+" link tag: "+stage,
		slog.Int64("chat_id", chatID),
		slog.Int64("link_id", dbLink.ID),
		slog.String("tag", tag),
	)
	if err = apply(ctx, s.queries, chatID, dbLink.ID, tag); err != nil {
		s.log.ErrorContext(ctx, "storage "+operation+" link tag: "+stage+" failed",
			slog.Int64("chat_id", chatID),
			slog.Int64("link_id", dbLink.ID),
			slog.String("tag", tag),
			slog.Any("error", err),
		)
		return err
	}

	s.log.DebugContext(ctx, "storage "+operation+" link tag: success",
		slog.Int64("chat_id", chatID),
		slog.Int64("link_id", dbLink.ID),
		slog.String("tag", tag),
	)

	return nil
}

func insertLinkMetaBatch(ctx context.Context, tx pgx.Tx, chatID, linkID int64, tags, filters []string) error {
	if len(tags)+len(filters) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, tag := range tags {
		batch.Queue("INSERT INTO link_tags (chat_id, link_id, tag) VALUES ($1, $2, $3)", chatID, linkID, tag)
	}
	for _, filter := range filters {
		batch.Queue("INSERT INTO link_filters (chat_id, link_id, filter) VALUES ($1, $2, $3)", chatID, linkID, filter)
	}

	br := tx.SendBatch(ctx, batch)
	defer func() { _ = br.Close() }()

	for range tags {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("insert link tag: %w", err)
		}
	}
	for range filters {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("insert link filter: %w", err)
		}
	}

	return nil
}

func (s *Storage) Publish(ctx context.Context, topic string, payload []byte) error {
	q := s.getQueries(ctx)
	if err := q.InsertOutboxEvent(ctx, pg.InsertOutboxEventParams{
		Topic:   topic,
		Payload: payload,
	}); err != nil {
		return wrapStorageInternal(err)
	}
	return nil
}

func (s *Storage) FetchPendingEvents(ctx context.Context, limit int) ([]outbox.OutboxEvent, error) {
	q := s.getQueries(ctx)
	rows, err := q.FetchPendingOutboxEvents(ctx, int32(limit))
	if err != nil {
		return nil, wrapStorageInternal(err)
	}

	events := make([]outbox.OutboxEvent, len(rows))
	for i, r := range rows {
		events[i] = outbox.OutboxEvent{
			ID:        r.ID,
			Topic:     r.Topic,
			Payload:   r.Payload,
			CreatedAt: r.CreatedAt.Time,
		}
	}
	return events, nil
}

func (s *Storage) MarkEventsProcessed(ctx context.Context, ids []int64) error {
	q := s.getQueries(ctx)
	if err := q.MarkOutboxEventsProcessed(ctx, ids); err != nil {
		return wrapStorageInternal(err)
	}
	return nil
}
