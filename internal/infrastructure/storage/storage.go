package storage

import (
	"context"
	"log/slog"
	"net/url"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	inmemory "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/in-memory"
	"go.uber.org/fx"
)

const (
	AccessTypeInMemory = "INMEMORY"
	AccessTypeSQL      = "SQL"
	AccessTypeORM      = "ORM"
)

type Backend interface {
	AddChat(ctx context.Context, chatID int64) error
	RemoveChat(ctx context.Context, chatID int64) error
	ChatExists(ctx context.Context, chatID int64) bool
	GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error)
	AddLink(ctx context.Context, chatID int64, link domain.Link) (*domain.Link, error)
	RemoveLink(ctx context.Context, chatID int64, linkURL url.URL) (*domain.Link, error)
	GetAllChatLinks(ctx context.Context) (map[int64][]domain.Link, error)
	UpdateLinkLastChecked(ctx context.Context, chatID int64, linkURL url.URL, at time.Time) error
}

func NewStorage(cfg config.StorageConfig, log *slog.Logger, lc fx.Lifecycle) (Backend, error) {
	return inmemory.NewStorage(log), nil
}
