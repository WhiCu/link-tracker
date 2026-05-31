package storage

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	srverror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/metrics"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain/outbox"
	infstorage "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type Storage struct {
	storage infstorage.Backend
	metrics *metrics.ScrapperMetrics
}

var _ service.Storage = (*Storage)(nil)
var _ service.SchedulerStorage = (*Storage)(nil)
var _ service.OutboxStorage = (*Storage)(nil)

func NewStorage(_ *slog.Logger, storage infstorage.Backend, metrics *metrics.ScrapperMetrics) *Storage {
	return &Storage{
		storage: storage,
		metrics: metrics,
	}
}

func (s *Storage) recordDuration(ctx context.Context, scopeType string, start time.Time) {
	if s.metrics == nil {
		return
	}
	if scopeType == "" {
		scopeType = "unknown"
	}
	durationMs := time.Since(start).Milliseconds()
	s.metrics.RequestDuration.Record(
		ctx,
		durationMs,
		metric.WithAttributes(
			attribute.String("scope", "database"),
			attribute.String("scope_type", scopeType),
		),
	)
}
func (s *Storage) upLinksOnTrack(ctx context.Context, domain string) {
	if s.metrics == nil {
		return
	}
	s.metrics.LinksOnTrack.Add(ctx, 1, metric.WithAttributes(
		attribute.String("tracked_source", domain),
	))
}
func (s *Storage) downLinksOnTrack(ctx context.Context, domain string) {
	if s.metrics == nil {
		return
	}
	s.metrics.LinksOnTrack.Add(ctx, -1, metric.WithAttributes(
		attribute.String("tracked_source", domain),
	))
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
	case errors.Is(err, srgerror.ErrTagNotFound):
		return srverror.ErrTagNotFound
	case errors.Is(err, srgerror.ErrTagAlreadyExists):
		return srverror.ErrTagAlreadyExists
	default:
		return err
	}
}

// AddChat implements [service.Storage].
func (s *Storage) AddChat(ctx context.Context, chatID int64) error {
	start := time.Now()
	defer s.recordDuration(ctx, "chats", start)
	return mapStorageError(s.storage.AddChat(ctx, chatID))
}

// AddLink implements [service.Storage].
func (s *Storage) AddLink(ctx context.Context, chatID int64, link domain.Link) (*domain.Link, error) {
	start := time.Now()
	defer s.recordDuration(ctx, "links", start)
	result, err := s.storage.AddLink(ctx, chatID, link)
	if err == nil {
		s.upLinksOnTrack(ctx, link.URL.Hostname())
	}
	return result, mapStorageError(err)
}

// ChatExists implements [service.Storage].
func (s *Storage) ChatExists(ctx context.Context, chatID int64) (bool, error) {
	start := time.Now()
	defer s.recordDuration(ctx, "chats", start)
	exists, err := s.storage.ChatExists(ctx, chatID)
	if err != nil {
		return false, fmt.Errorf("chat exists: %w", err)
	}

	return exists, nil
}

// GetLinks implements [service.Storage].
func (s *Storage) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	start := time.Now()
	defer s.recordDuration(ctx, "links", start)
	result, err := s.storage.GetLinks(ctx, chatID)
	return result, mapStorageError(err)
}

// RemoveChat implements [service.Storage].
func (s *Storage) RemoveChat(ctx context.Context, chatID int64) error {
	start := time.Now()
	defer s.recordDuration(ctx, "chats", start)
	return mapStorageError(s.storage.RemoveChat(ctx, chatID))
}

// RemoveLink implements [service.Storage].
func (s *Storage) RemoveLink(ctx context.Context, chatID int64, linkURL url.URL) (*domain.Link, error) {
	start := time.Now()
	defer s.recordDuration(ctx, "links", start)
	result, err := s.storage.RemoveLink(ctx, chatID, linkURL)
	if err == nil {
		s.downLinksOnTrack(ctx, result.URL.Hostname())
	}
	return result, mapStorageError(err)
}

// AddLinkTag implements [service.Storage].
func (s *Storage) AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	start := time.Now()
	defer s.recordDuration(ctx, "link_tags", start)
	return mapStorageError(s.storage.AddLinkTag(ctx, chatID, linkURL, tag))
}

// RemoveLinkTag implements [service.Storage].
func (s *Storage) RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	start := time.Now()
	defer s.recordDuration(ctx, "link_tags", start)
	return mapStorageError(s.storage.RemoveLinkTag(ctx, chatID, linkURL, tag))
}

// GetLinksToCheck implements [service.SchedulerStorage].
func (s *Storage) GetLinksToCheck(ctx context.Context, pageSize int, fn func(chatLinks map[int64][]domain.Link) error) error {
	start := time.Now()
	defer s.recordDuration(ctx, "links", start)
	err := s.storage.GetLinksToCheck(ctx, pageSize, fn)
	if err != nil {
		return fmt.Errorf("get links to check: %w", err)
	}

	return nil
}

// UpdateLinkLastChecked implements [service.SchedulerStorage].
func (s *Storage) UpdateLinkLastChecked(ctx context.Context, linkURL url.URL) error {
	start := time.Now()
	defer s.recordDuration(ctx, "links", start)
	return mapStorageError(s.storage.UpdateLinkLastChecked(ctx, linkURL))
}

// FetchPendingEvents implements [service.OutboxStorage].
func (s *Storage) FetchPendingEvents(ctx context.Context, limit int) ([]outbox.Event, error) {
	start := time.Now()
	defer s.recordDuration(ctx, "outbox", start)
	events, err := s.storage.FetchPendingEvents(ctx, limit)
	if err != nil {
		return nil, mapStorageError(err)
	}
	return events, nil
}

// MarkEventsProcessed implements [service.OutboxStorage].
func (s *Storage) MarkEventsProcessed(ctx context.Context, ids []int64) error {
	start := time.Now()
	defer s.recordDuration(ctx, "outbox", start)
	if err := s.storage.MarkEventsProcessed(ctx, ids); err != nil {
		return mapStorageError(err)
	}
	return nil
}

// Publish implements [service.OutboxStorage].
func (s *Storage) Publish(ctx context.Context, topic string, payload []byte) error {
	start := time.Now()
	defer s.recordDuration(ctx, "outbox", start)
	if err := s.storage.Publish(ctx, topic, payload); err != nil {
		return mapStorageError(err)
	}
	return nil
}

// RunInTransaction implements [service.OutboxStorage].
func (s *Storage) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	start := time.Now()
	defer s.recordDuration(ctx, "outbox", start)
	if err := s.storage.RunInTransaction(ctx, fn); err != nil {
		return mapStorageError(err)
	}
	return nil
}
