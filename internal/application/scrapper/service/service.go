package service

import (
	"context"
	"log/slog"
	"net/url"

	srverror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/error"
	server "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/server/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Client interface {
	SendUpdate(ctx context.Context, update domain.LinkUpdate) error
}

type Storage interface {
	AddChat(ctx context.Context, chatID int64) error
	RemoveChat(ctx context.Context, chatID int64) error
	ChatExists(ctx context.Context, chatID int64) bool
	GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error)
	AddLink(ctx context.Context, chatID int64, link domain.Link) (*domain.Link, error)
	RemoveLink(ctx context.Context, chatID int64, linkURL url.URL) (*domain.Link, error)
}

type Service struct {
	client  Client
	storage Storage
	log     *slog.Logger
}

var _ server.Service = (*Service)(nil)

// RegisterChat implements [server.Service]
func (s *Service) RegisterChat(ctx context.Context, chatID int64) error {
	s.log.DebugContext(ctx, "registering chat", slog.Int64("chatID", chatID))

	if err := s.storage.AddChat(ctx, chatID); err != nil {
		return err
	}

	s.log.InfoContext(ctx, "chat registered", slog.Int64("chatID", chatID))

	return nil
}

// DeleteChat implements [server.Service]
func (s *Service) DeleteChat(ctx context.Context, chatID int64) error {
	s.log.DebugContext(ctx, "deleting chat", slog.Int64("chatID", chatID))

	if err := s.storage.RemoveChat(ctx, chatID); err != nil {
		return err
	}

	s.log.InfoContext(ctx, "chat deleted", slog.Int64("chatID", chatID))

	return nil
}

// GetLinks implements [server.Service]
func (s *Service) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	s.log.DebugContext(ctx, "getting links", slog.Int64("chatID", chatID))

	links, err := s.storage.GetLinks(ctx, chatID)
	if err != nil {
		return nil, err
	}

	s.log.DebugContext(ctx, "links retrieved",
		slog.Int64("chatID", chatID),
		slog.Int("count", len(links)),
	)

	return links, nil
}

// AddLink implements [server.Service]
func (s *Service) AddLink(ctx context.Context, chatID int64, link url.URL, tags, filters []string) (*domain.Link, error) {
	s.log.DebugContext(ctx, "adding link",
		slog.Int64("chatID", chatID),
		slog.String("url", link.String()),
	)

	if !s.storage.ChatExists(ctx, chatID) {
		return nil, srverror.ErrChatNotFound
	}

	domainLink := domain.Link{
		URL:     link,
		Tags:    tags,
		Filters: filters,
	}

	added, err := s.storage.AddLink(ctx, chatID, domainLink)
	if err != nil {
		return nil, err
	}

	s.log.InfoContext(ctx, "link added",
		slog.Int64("chatID", chatID),
		slog.Int64("linkID", added.ID),
		slog.String("url", link.String()),
	)

	return added, nil
}

// RemoveLink implements [server.Service]
func (s *Service) RemoveLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error) {
	s.log.DebugContext(ctx, "removing link",
		slog.Int64("chatID", chatID),
		slog.String("url", link.String()),
	)

	if !s.storage.ChatExists(ctx, chatID) {
		return nil, srverror.ErrChatNotFound
	}

	removed, err := s.storage.RemoveLink(ctx, chatID, link)
	if err != nil {
		return nil, err
	}

	s.log.InfoContext(ctx, "link removed",
		slog.Int64("chatID", chatID),
		slog.Int64("linkID", removed.ID),
		slog.String("url", link.String()),
	)

	return removed, nil
}

// New creates a new Service.
func New(log *slog.Logger, client Client, storage Storage) *Service {
	return &Service{
		client:  client,
		storage: storage,
		log:     log,
	}
}
