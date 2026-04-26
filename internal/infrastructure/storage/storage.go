package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the pgx driver for database/sql
	"github.com/pressly/goose/v3"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain/outbox"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	inmemory "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/in-memory"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/orm"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/rawsql"
	"go.uber.org/fx"
)

const (
	AccessTypeInMemory = "INMEMORY"
	AccessTypeSQL      = "SQL"
	AccessTypeORM      = "ORM"
)

type BaseBackend interface {
	AddChat(ctx context.Context, chatID int64) error
	RemoveChat(ctx context.Context, chatID int64) error
	ChatExists(ctx context.Context, chatID int64) (bool, error)
	GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error)
	AddLink(ctx context.Context, chatID int64, link domain.Link) (*domain.Link, error)
	RemoveLink(ctx context.Context, chatID int64, linkURL url.URL) (*domain.Link, error)
	GetLinksToCheck(ctx context.Context, pageSize int, fn func(chatLinks map[int64][]domain.Link) error) error
	UpdateLinkLastChecked(ctx context.Context, linkURL url.URL) error
	AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error
	RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error
}

type OutboxBackend interface {
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	Publish(ctx context.Context, topic string, payload []byte) error
	FetchPendingEvents(ctx context.Context, limit int) ([]outbox.Event, error)
	MarkEventsProcessed(ctx context.Context, ids []int64) error
	UpdateLinkLastChecked(ctx context.Context, linkURL url.URL) error
}

type Backend interface {
	BaseBackend
	OutboxBackend
}

var _ service.Storage = (Backend)(nil)
var _ service.SchedulerStorage = (Backend)(nil)
var _ service.OutboxStorage = (Backend)(nil)

func NewStorage(cfg config.StorageConfig, log *slog.Logger, lc fx.Lifecycle) (Backend, error) {
	accessType := strings.ToUpper(strings.TrimSpace(cfg.AccessType))

	if err := runGooseMigrations(cfg, log); err != nil {
		return nil, err
	}

	switch accessType {
	case "", AccessTypeInMemory:
		log.Info("using in-memory storage")
		return inmemory.NewStorage(log), nil
	case AccessTypeSQL:
		log.Info("using raw SQL storage")
		storage, err := rawsql.NewStorage(cfg, log, lc)
		if err != nil {
			return nil, fmt.Errorf("create raw sql storage: %w", err)
		}
		return storage, nil
	case AccessTypeORM:
		log.Info("using ORM storage")
		return orm.NewStorage(cfg, log, lc), nil
	default:
		return nil, fmt.Errorf("unknown storage access type: %s", cfg.AccessType)
	}
}

func runGooseMigrations(cfg config.StorageConfig, log *slog.Logger) error {
	goose.SetBaseFS(nil)

	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		return fmt.Errorf("open migration connection: %w", err)
	}
	defer func() { _ = db.Close() }()

	migrationsDir := cfg.MigrationsDir
	if !filepath.IsAbs(migrationsDir) {
		wd, wdErr := os.Getwd()
		if wdErr != nil {
			return fmt.Errorf("get working directory: %w", wdErr)
		}
		migrationsDir = filepath.Join(wd, migrationsDir)
	}

	if err = goose.Up(db, migrationsDir); err != nil {
		if errors.Is(err, goose.ErrNoNextVersion) {
			log.Info("no new migrations to apply")
			return nil
		}
		return fmt.Errorf("apply migrations: %w", err)
	}
	log.Info("migrations applied successfully")

	return nil
}
