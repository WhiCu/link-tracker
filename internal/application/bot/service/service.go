package service

import (
	"context"
	"log/slog"
	"net/url"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Client interface {
	RegisterChat(ctx context.Context, chatID int64) error
	GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error)
	AddLink(ctx context.Context, chatID int64, link url.URL, tags []string) (*domain.Link, error)
	RemoveLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error)
}

type Service struct {
	client Client
	log    *slog.Logger
}

func New(log *slog.Logger, client Client) *Service {
	return &Service{log: log, client: client}
}

// RegisterChat registers a chat via scrapper API.
func (s *Service) RegisterChat(ctx context.Context, chatID int64) error {
	return s.client.RegisterChat(ctx, chatID)
}

// GetLinks returns tracked links, optionally filtered by tag.
func (s *Service) GetLinks(ctx context.Context, chatID int64, tag string) ([]domain.Link, error) {
	links, err := s.client.GetLinks(ctx, chatID)
	if err != nil {
		return nil, err
	}

	if tag == "" {
		return links, nil
	}

	filtered := make([]domain.Link, 0)
	for _, l := range links {
		for _, t := range l.Tags {
			if t == tag {
				filtered = append(filtered, l)
				break
			}
		}
	}

	return filtered, nil
}

// AddLink adds a link to tracking.
func (s *Service) AddLink(ctx context.Context, chatID int64, link url.URL, tags []string) (*domain.Link, error) {
	return s.client.AddLink(ctx, chatID, link, tags)
}

// RemoveLink removes a link from tracking.
func (s *Service) RemoveLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error) {
	return s.client.RemoveLink(ctx, chatID, link)
}

// SendUpdate implements [server.Service].
func (s *Service) SendUpdate(ctx context.Context, update domain.LinkUpdate) error {
	s.log.InfoContext(ctx, "processing link update",
		slog.Int64("id", update.ID),
		slog.String("url", update.URL.String()),
		slog.Int("chats", len(update.TgChatIDs)),
	)

	return nil
}
