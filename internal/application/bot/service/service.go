package service

import (
	"context"
	"log/slog"
	"net/url"
	"slices"

	boterrors "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/server/tg"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Client interface {
	RegisterChat(ctx context.Context, chatID int64) error
	DeleteChat(ctx context.Context, chatID int64) error
	GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error)
	AddLink(ctx context.Context, chatID int64, link url.URL, tags []string) (*domain.Link, error)
	DeleteLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error)
}

type Service struct {
	client Client
	log    *slog.Logger
}

var _ tg.Service = (*Service)(nil)

func New(log *slog.Logger, client Client) *Service {
	return &Service{log: log, client: client}
}

func (s *Service) RegisterChat(ctx context.Context, chatID int64) error {
	if err := s.client.RegisterChat(ctx, chatID); err != nil {
		s.log.ErrorContext(ctx, "register chat", slog.Any("error", err))
		return boterrors.ToUserError(err)
	}
	return nil
}

func (s *Service) DeleteChat(ctx context.Context, chatID int64) error {
	if err := s.client.DeleteChat(ctx, chatID); err != nil {
		s.log.ErrorContext(ctx, "delete chat", slog.Any("error", err))
		return boterrors.ToUserError(err)
	}
	return nil
}

func (s *Service) GetLinks(ctx context.Context, chatID int64, tags []string) ([]domain.Link, error) {
	links, err := s.client.GetLinks(ctx, chatID)
	if err != nil {
		s.log.ErrorContext(ctx, "get links", slog.Any("error", err))
		return nil, boterrors.ToUserError(err)
	}

	if len(tags) == 0 {
		return links, nil
	}

	filtered := make([]domain.Link, 0)
	for _, l := range links {
		for _, t := range l.Tags {
			if slices.Contains(tags, t) {
				filtered = append(filtered, l)
				break
			}
		}
	}

	return filtered, nil
}

func (s *Service) AddLink(ctx context.Context, chatID int64, link url.URL, tags []string, filters []string) (*domain.Link, error) {
	l, err := s.client.AddLink(ctx, chatID, link, tags)
	if err != nil {
		s.log.ErrorContext(ctx, "add link", slog.Any("error", err))
		return nil, boterrors.ToUserError(err)
	}
	return l, nil
}

func (s *Service) DeleteLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error) {
	l, err := s.client.DeleteLink(ctx, chatID, link)
	if err != nil {
		s.log.ErrorContext(ctx, "delete link", slog.Any("error", err))
		return nil, boterrors.ToUserError(err)
	}
	return l, nil
}
