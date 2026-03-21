package storage

import (
	"context"
	"errors"
	"log/slog"
	"net/url"

	srverror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	infstorage "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"
)

type Storage struct {
	storage infstorage.Backend
}

var _ service.Storage = (*Storage)(nil)
var _ service.SchedulerStorage = (*Storage)(nil)

func NewStorage(_ *slog.Logger, storage infstorage.Backend) *Storage {
	return &Storage{
		storage: storage,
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
func (s *Storage) ChatExists(ctx context.Context, chatID int64) (bool, error) {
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

// GetLinksToCheck implements [service.SchedulerStorage].
func (s *Storage) GetLinksToCheck(ctx context.Context, pageSize int, fn func(chatLinks map[int64][]domain.Link) error) error {
	return s.storage.GetLinksToCheck(ctx, pageSize, fn)
}

// UpdateLinkLastChecked implements [service.SchedulerStorage].
func (s *Storage) UpdateLinkLastChecked(ctx context.Context, linkURL url.URL) error {
	return mapStorageError(s.storage.UpdateLinkLastChecked(ctx, linkURL))
}
