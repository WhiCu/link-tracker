package rawsql

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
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

func NewStorage(cfg config.StorageConfig, log *slog.Logger, lc fx.Lifecycle) (*Storage, error) {
	connCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	connCfg.MaxConns = int32(cfg.MaxOpenConns)
	connCfg.MinConns = int32(cfg.MaxIdleConns)
	connCfg.MaxConnLifetime = cfg.ConnMaxLifetime
	connCfg.MaxConnIdleTime = cfg.ConnMaxIdleTime

	db, err := pgxpool.NewWithConfig(context.Background(), connCfg)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	queries := pg.New(db)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := db.Ping(ctx); err != nil {
				return fmt.Errorf("ping database: %w", err)
			}
			log.Info("storage connected", slog.String("host", cfg.Host), slog.String("port", cfg.Port))
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("storage disconnecting")
			db.Close()
			return nil
		},
	})

	return &Storage{
		db:      db,
		queries: queries,
		log:     log,
	}, nil
}

// AddChat implements [service.Storage].
func (s *Storage) AddChat(ctx context.Context, chatID int64) error {
	err := s.queries.CreateChat(ctx, chatID)
	if err != nil {
		if isUniqueViolation(err) {
			return srgerror.ErrChatAlreadyExists
		}
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return nil
}

// RemoveChat implements [service.Storage].
func (s *Storage) RemoveChat(ctx context.Context, chatID int64) error {
	res, err := s.queries.DeleteChat(ctx, chatID)
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	rows := res.RowsAffected()
	if rows == 0 {
		return srgerror.ErrChatNotFound
	}
	return nil
}

// ChatExists implements [service.Storage].
func (s *Storage) ChatExists(ctx context.Context, chatID int64) (bool, error) {
	exists, err := s.queries.ChatExists(ctx, chatID)
	if err != nil {
		return false, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	return exists, nil
}

// GetLinks implements [service.Storage].
func (s *Storage) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	exists, err := s.queries.ChatExists(ctx, chatID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	if !exists {
		return nil, srgerror.ErrChatNotFound
	}

	dbLinks, err := s.queries.GetLinksByChat(ctx, chatID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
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
	var result *domain.Link

	err := s.runInTx(ctx, func(ctx context.Context, tx pgx.Tx, q *pg.Queries) error {
		exists, err := q.ChatExists(ctx, chatID)
		if err != nil {
			return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
		}
		if !exists {
			return srgerror.ErrChatNotFound
		}

		dbLink, err := q.UpsertLink(ctx, link.URL.String())
		if err != nil {
			return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
		}

		err = q.CreateChatLink(ctx, pg.CreateChatLinkParams{
			ChatID: chatID,
			LinkID: dbLink.ID,
		})
		if err != nil {
			if isUniqueViolation(err) {
				return srgerror.ErrLinkAlreadyExists
			}
			return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
		}

		if err = insertLinkMetaBatch(ctx, tx, chatID, dbLink.ID, link.Tags, link.Filters); err != nil {
			return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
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
	var result *domain.Link

	err := s.runInTx(ctx, func(ctx context.Context, _ pgx.Tx, q *pg.Queries) error {
		dbLink, err := q.GetLinkByURL(ctx, linkURL.String())
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return srgerror.ErrLinkNotFound
			}
			return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
		}

		exists, err := q.ChatLinkExists(ctx, pg.ChatLinkExistsParams{
			ChatID: chatID,
			LinkID: dbLink.ID,
		})
		if err != nil {
			return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
		}
		if !exists {
			return srgerror.ErrLinkNotFound
		}

		if err = q.DeleteChatLink(ctx, pg.DeleteChatLinkParams{
			ChatID: chatID,
			LinkID: dbLink.ID,
		}); err != nil {
			return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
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

// GetLinksToCheck implements [service.SchedulerStorage].
func (s *Storage) GetLinksToCheck(ctx context.Context, pageSize int, fn func(chatLinks map[int64][]domain.Link) error) error {
	var lastChatID, lastLinkID int64
	limit := pageSize

	for {
		rows, err := s.queries.GetChatLinksPage(ctx, pg.GetChatLinksPageParams{
			Limit:    int32(limit),
			ChatID:   lastChatID,
			ChatID_2: lastLinkID,
		})
		if err != nil {
			return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
		}

		if len(rows) == 0 {
			break
		}

		result := make(map[int64][]domain.Link)

		for _, row := range rows {
			parsedURL, err := parseURL(row.Url)
			if err != nil {
				return err
			}

			result[row.ChatID] = append(result[row.ChatID], domain.Link{
				ID:            row.ID,
				URL:           parsedURL,
				Tags:          row.Tags,
				Filters:       row.Filters,
				LastCheckedAt: row.LastCheckedAt.Time,
			})
		}

		if err := fn(result); err != nil {
			return err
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
	res, err := s.queries.UpdateLinkLastChecked(ctx, linkURL.String())
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	if res.RowsAffected() == 0 {
		return srgerror.ErrLinkNotFound
	}

	return nil
}

func (s *Storage) runInTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx, q *pg.Queries) error) (err error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
	}
	defer func() {
		if err != nil {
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
	defer br.Close()

	for range tags {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	for range filters {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}

	return nil
}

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
