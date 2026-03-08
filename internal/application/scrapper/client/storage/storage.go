package storage

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"time"

	srverror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"
	inmemory "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/in-memory"
)

// TODO: добавить сопостовление ошибок между слоями (например, если в storage возвращается srgerror.ErrChatNotFound, то в scrapper возвращать srverror.ErrChatNotFound).
// Это просто временная обёртка, над [inmemory.Storage].
// В будущем здесь будет больше кода, так как storage не будет заточен на конкретную реализациюю
// Storage is a storage for the scrapper service.
type Storage struct {
	storage *inmemory.Storage
	log     *slog.Logger
}

var _ service.Storage = (*Storage)(nil)

func NewStorage(log *slog.Logger, storage *inmemory.Storage) *Storage {
	return &Storage{
		storage: storage,
		log:     log,
	}
}

func mapStorageError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, srgerror.ErrChatNotFound):
		return srverror.ErrChatNotFound
	case errors.Is(err, srgerror.ErrChatAlreadyExists):
		return srverror.ErrChatAlreadyExists
	case errors.Is(err, srgerror.ErrLinkNotFound):
		return srverror.ErrLinkNotFound
	case errors.Is(err, srgerror.ErrLinkAlreadyExists):
		return srverror.ErrLinkAlreadyExists
	default:
		return err
	}
}

// AddChat implements [service.Storage].
func (s *Storage) AddChat(ctx context.Context, chatID int64) error {
	return mapStorageError(s.storage.AddChat(ctx, chatID))
}

// AddLink implements [service.Storage].
func (s *Storage) AddLink(ctx context.Context, chatID int64, link domain.Link) (*domain.Link, error) {
	result, err := s.storage.AddLink(ctx, chatID, link)
	return result, mapStorageError(err)
}

// ChatExists implements [service.Storage].
func (s *Storage) ChatExists(ctx context.Context, chatID int64) bool {
	return s.storage.ChatExists(ctx, chatID)
}

// GetLinks implements [service.Storage].
func (s *Storage) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	result, err := s.storage.GetLinks(ctx, chatID)
	return result, mapStorageError(err)
}

// RemoveChat implements [service.Storage].
func (s *Storage) RemoveChat(ctx context.Context, chatID int64) error {
	return mapStorageError(s.storage.RemoveChat(ctx, chatID))
}

// RemoveLink implements [service.Storage].
func (s *Storage) RemoveLink(ctx context.Context, chatID int64, linkURL url.URL) (*domain.Link, error) {
	result, err := s.storage.RemoveLink(ctx, chatID, linkURL)
	return result, mapStorageError(err)
}

// GetAllChatLinks implements [service.Storage].
func (s *Storage) GetAllChatLinks(ctx context.Context) (map[int64][]domain.Link, error) {
	return s.storage.GetAllChatLinks(ctx)
}

// UpdateLinkLastChecked implements [service.Storage].
func (s *Storage) UpdateLinkLastChecked(ctx context.Context, chatID int64, linkURL url.URL, at time.Time) error {
	return mapStorageError(s.storage.UpdateLinkLastChecked(ctx, chatID, linkURL, at))
}
