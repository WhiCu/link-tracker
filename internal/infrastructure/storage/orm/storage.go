package orm

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/url"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"
	"go.uber.org/fx"
)

// Storage implementation of [service.Storage]
type Storage struct {
	db    *bun.DB
	query *Query
	log   *slog.Logger
}

var _ service.Storage = (*Storage)(nil)
var _ service.SchedulerStorage = (*Storage)(nil)

func NewStorage(cfg config.StorageConfig, log *slog.Logger, lc fx.Lifecycle) *Storage {
	sqldb := sql.OpenDB(pgdriver.NewConnector(
		pgdriver.WithAddr(cfg.HostPort()),
		pgdriver.WithUser(cfg.User),
		pgdriver.WithPassword(cfg.Pass),
		pgdriver.WithDatabase(cfg.Name),
		pgdriver.WithReadTimeout(cfg.ReadTimeout),
		pgdriver.WithWriteTimeout(cfg.WriteTimeout),
		pgdriver.WithInsecure(cfg.Insecure),
	))

	sqldb.SetMaxOpenConns(cfg.MaxOpenConns)
	sqldb.SetMaxIdleConns(cfg.MaxIdleConns)
	sqldb.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqldb.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	db := bun.NewDB(sqldb, pgdialect.New())

	query := newQuery(db)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := db.PingContext(ctx); err != nil {
				return fmt.Errorf("ping database: %w", err)
			}
			log.Info("storage connected", slog.String("host", cfg.Host), slog.String("port", cfg.Port))
			return nil
		},
		OnStop: func(_ context.Context) error {
			log.Info("storage disconnecting")
			return db.Close()
		},
	})

	return &Storage{
		db:    db,
		query: query,
		log:   log,
	}
}

// AddChat implements [service.Storage].
func (s *Storage) AddChat(ctx context.Context, chatID int64) error {
	s.log.DebugContext(ctx, "storage add chat", slog.Int64("chat_id", chatID))
	return s.query.createChat(ctx, chatID)
}

// RemoveChat implements [service.Storage].
func (s *Storage) RemoveChat(ctx context.Context, chatID int64) error {
	s.log.DebugContext(ctx, "storage remove chat", slog.Int64("chat_id", chatID))
	return s.query.deleteChat(ctx, chatID)
}

// ChatExists implements [service.Storage].
func (s *Storage) ChatExists(ctx context.Context, chatID int64) (bool, error) {
	s.log.DebugContext(ctx, "storage chat exists", slog.Int64("chat_id", chatID))
	return s.query.chatExists(ctx, chatID)
}

// GetLinks implements [service.Storage].
func (s *Storage) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	s.log.DebugContext(ctx, "storage get links", slog.Int64("chat_id", chatID))
	exists, err := s.query.chatExists(ctx, chatID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, srgerror.ErrChatNotFound
	}

	rows, err := s.query.getLinksByChat(ctx, chatID)
	if err != nil {
		return nil, err
	}

	result := make([]domain.Link, 0, len(rows))
	for _, row := range rows {
		parsedURL, parseErr := parseURL(row.URL)
		if parseErr != nil {
			return nil, parseErr
		}
		result = append(result, domain.Link{
			ID:            row.ID,
			URL:           parsedURL,
			Tags:          row.Tags,
			Filters:       row.Filters,
			LastCheckedAt: row.LastCheckedAt,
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

	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		q := s.query.WithTx(tx)

		exists, err := q.chatExists(ctx, chatID)
		if err != nil {
			return err
		}
		if !exists {
			return srgerror.ErrChatNotFound
		}

		dbLink, err := q.upsertLink(ctx, link.URL.String())
		if err != nil {
			return err
		}

		if err = q.createChatLink(ctx, chatID, dbLink.ID); err != nil {
			return err
		}

		if len(link.Tags) > 0 {
			tags := make([]LinkTag, 0, len(link.Tags))
			for _, tag := range link.Tags {
				tags = append(tags, LinkTag{ChatID: chatID, LinkID: dbLink.ID, Tag: tag})
			}
			if _, err = tx.NewInsert().Model(&tags).Exec(ctx); err != nil {
				return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
			}
		}

		if len(link.Filters) > 0 {
			filters := make([]LinkFilter, 0, len(link.Filters))
			for _, filter := range link.Filters {
				filters = append(filters, LinkFilter{ChatID: chatID, LinkID: dbLink.ID, Filter: filter})
			}
			if _, err = tx.NewInsert().Model(&filters).Exec(ctx); err != nil {
				return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
			}
		}

		parsedURL, err := url.Parse(dbLink.URL)
		if err != nil {
			return fmt.Errorf("%w: %w", srgerror.ErrStorageInternal, err)
		}
		result = &domain.Link{
			ID:            dbLink.ID,
			URL:           *parsedURL,
			Tags:          link.Tags,
			Filters:       link.Filters,
			LastCheckedAt: dbLink.LastCheckedAt,
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("add link transaction: %w", err)
	}

	return result, nil
}

// RemoveLink implements [service.Storage].
func (s *Storage) RemoveLink(ctx context.Context, chatID int64, linkURL url.URL) (*domain.Link, error) {
	s.log.DebugContext(ctx, "storage remove link",
		slog.Int64("chat_id", chatID),
		slog.String("url", linkURL.String()),
	)

	var result *domain.Link

	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		q := s.query.WithTx(tx)

		dbLink, err := q.getLinkByURL(ctx, linkURL.String())
		if err != nil {
			return err
		}

		exists, err := q.chatLinkExists(ctx, chatID, dbLink.ID)
		if err != nil {
			return err
		}
		if !exists {
			return srgerror.ErrLinkNotFound
		}

		if err = q.deleteChatLink(ctx, chatID, dbLink.ID); err != nil {
			return err
		}

		parsedURL, err := parseURL(dbLink.URL)
		if err != nil {
			return err
		}
		result = &domain.Link{
			ID:            dbLink.ID,
			URL:           parsedURL,
			LastCheckedAt: dbLink.LastCheckedAt,
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("remove link transaction: %w", err)
	}

	return result, nil
}

// AddLinkTag adds a tag to a tracked link for a chat.
func (s *Storage) AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	urlStr := linkURL.String()
	s.log.DebugContext(ctx, "storage add link tag",
		slog.Int64("chat_id", chatID),
		slog.String("url", urlStr),
		slog.String("host", linkURL.Host),
		slog.String("path", linkURL.Path),
		slog.String("tag", tag),
	)

	s.log.DebugContext(ctx, "storage add link tag: lookup link by url", slog.String("url", urlStr))
	dbLink, err := s.query.getLinkByURL(ctx, urlStr)
	if err != nil {
		s.log.ErrorContext(ctx, "storage add link tag: lookup link failed",
			slog.String("url", urlStr),
			slog.Any("error", err),
		)
		return err
	}
	s.log.DebugContext(ctx, "storage add link tag: link resolved",
		slog.Int64("link_id", dbLink.ID),
		slog.String("resolved_url", dbLink.URL),
	)

	s.log.DebugContext(ctx, "storage add link tag: check chat-link relation",
		slog.Int64("chat_id", chatID),
		slog.Int64("link_id", dbLink.ID),
	)
	exists, err := s.query.chatLinkExists(ctx, chatID, dbLink.ID)
	if err != nil {
		s.log.ErrorContext(ctx, "storage add link tag: chat-link check failed",
			slog.Int64("chat_id", chatID),
			slog.Int64("link_id", dbLink.ID),
			slog.Any("error", err),
		)
		return err
	}
	if !exists {
		s.log.DebugContext(ctx, "storage add link tag: chat-link relation not found",
			slog.Int64("chat_id", chatID),
			slog.Int64("link_id", dbLink.ID),
		)
		return srgerror.ErrLinkNotFound
	}

	s.log.DebugContext(ctx, "storage add link tag: create tag",
		slog.Int64("chat_id", chatID),
		slog.Int64("link_id", dbLink.ID),
		slog.String("tag", tag),
	)
	if err = s.query.createLinkTag(ctx, chatID, dbLink.ID, tag); err != nil {
		s.log.ErrorContext(ctx, "storage add link tag: create tag failed",
			slog.Int64("chat_id", chatID),
			slog.Int64("link_id", dbLink.ID),
			slog.String("tag", tag),
			slog.Any("error", err),
		)
		return err
	}

	s.log.DebugContext(ctx, "storage add link tag: success",
		slog.Int64("chat_id", chatID),
		slog.Int64("link_id", dbLink.ID),
		slog.String("tag", tag),
	)

	return nil
}

// RemoveLinkTag removes a tag from a tracked link for a chat.
func (s *Storage) RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	urlStr := linkURL.String()
	s.log.DebugContext(ctx, "storage remove link tag",
		slog.Int64("chat_id", chatID),
		slog.String("url", urlStr),
		slog.String("host", linkURL.Host),
		slog.String("path", linkURL.Path),
		slog.String("tag", tag),
	)

	s.log.DebugContext(ctx, "storage remove link tag: lookup link by url", slog.String("url", urlStr))
	dbLink, err := s.query.getLinkByURL(ctx, urlStr)
	if err != nil {
		s.log.ErrorContext(ctx, "storage remove link tag: lookup link failed",
			slog.String("url", urlStr),
			slog.Any("error", err),
		)
		return err
	}
	s.log.DebugContext(ctx, "storage remove link tag: link resolved",
		slog.Int64("link_id", dbLink.ID),
		slog.String("resolved_url", dbLink.URL),
	)

	s.log.DebugContext(ctx, "storage remove link tag: check chat-link relation",
		slog.Int64("chat_id", chatID),
		slog.Int64("link_id", dbLink.ID),
	)
	exists, err := s.query.chatLinkExists(ctx, chatID, dbLink.ID)
	if err != nil {
		s.log.ErrorContext(ctx, "storage remove link tag: chat-link check failed",
			slog.Int64("chat_id", chatID),
			slog.Int64("link_id", dbLink.ID),
			slog.Any("error", err),
		)
		return err
	}
	if !exists {
		s.log.DebugContext(ctx, "storage remove link tag: chat-link relation not found",
			slog.Int64("chat_id", chatID),
			slog.Int64("link_id", dbLink.ID),
		)
		return srgerror.ErrLinkNotFound
	}

	s.log.DebugContext(ctx, "storage remove link tag: delete tag",
		slog.Int64("chat_id", chatID),
		slog.Int64("link_id", dbLink.ID),
		slog.String("tag", tag),
	)
	if err = s.query.deleteLinkTag(ctx, chatID, dbLink.ID, tag); err != nil {
		s.log.ErrorContext(ctx, "storage remove link tag: delete tag failed",
			slog.Int64("chat_id", chatID),
			slog.Int64("link_id", dbLink.ID),
			slog.String("tag", tag),
			slog.Any("error", err),
		)
		return err
	}

	s.log.DebugContext(ctx, "storage remove link tag: success",
		slog.Int64("chat_id", chatID),
		slog.Int64("link_id", dbLink.ID),
		slog.String("tag", tag),
	)

	return nil
}

// GetLinksToCheck implements [service.SchedulerStorage].
func (s *Storage) GetLinksToCheck(ctx context.Context, pageSize int, fn func(chatLinks map[int64][]domain.Link) error) error {
	s.log.DebugContext(ctx, "storage get links to check", slog.Int("page_size", pageSize))

	var lastChatID, lastLinkID int64
	limit := pageSize

	for {
		rows, err := s.query.getChatLinksPage(ctx, limit, lastChatID, lastLinkID)
		if err != nil {
			return err
		}

		if len(rows) == 0 {
			break
		}

		result := make(map[int64][]domain.Link)

		for _, row := range rows {
			parsedURL, parseErr := parseURL(row.URL)
			if parseErr != nil {
				return parseErr
			}
			result[row.ChatID] = append(result[row.ChatID], domain.Link{
				ID:            row.ID,
				URL:           parsedURL,
				Tags:          row.Tags,
				Filters:       row.Filters,
				LastCheckedAt: row.LastCheckedAt,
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
	return s.query.updateLinkLastChecked(ctx, linkURL.String())
}
