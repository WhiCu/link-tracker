package service

import (
	"context"
	"fmt"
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
	AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error
	RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error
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
	s.log.DebugContext(ctx, "registering chat", slog.Int64("chatID", chatID))
	if err := s.client.RegisterChat(ctx, chatID); err != nil {
		s.log.ErrorContext(ctx, "register chat", slog.Any("error", err))
		return fmt.Errorf("%w", boterrors.ToUserError(err))
	}
	s.log.InfoContext(ctx, "chat registered", slog.Int64("chatID", chatID))
	return nil
}

func (s *Service) DeleteChat(ctx context.Context, chatID int64) error {
	s.log.DebugContext(ctx, "deleting chat", slog.Int64("chatID", chatID))
	if err := s.client.DeleteChat(ctx, chatID); err != nil {
		s.log.ErrorContext(ctx, "delete chat", slog.Any("error", err))
		return fmt.Errorf("%w", boterrors.ToUserError(err))
	}
	s.log.InfoContext(ctx, "chat deleted", slog.Int64("chatID", chatID))
	return nil
}

func (s *Service) GetLinks(ctx context.Context, chatID int64, tags []string) ([]domain.Link, error) {
	s.log.DebugContext(ctx, "getting links", slog.Int64("chatID", chatID))
	links, err := s.client.GetLinks(ctx, chatID)
	if err != nil {
		s.log.ErrorContext(ctx, "get links", slog.Any("error", err))
		return nil, fmt.Errorf("%w", boterrors.ToUserError(err))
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

	s.log.InfoContext(ctx, "links retrieved",
		slog.Int64("chatID", chatID),
		slog.Int("count", len(links)),
	)
	return filtered, nil
}

func (s *Service) AddLink(ctx context.Context, chatID int64, link url.URL, tags []string, _ []string) (*domain.Link, error) {
	s.log.DebugContext(ctx, "adding link",
		slog.Int64("chatID", chatID),
		slog.String("url", link.String()),
	)
	l, err := s.client.AddLink(ctx, chatID, link, tags)
	if err != nil {
		s.log.ErrorContext(ctx, "add link", slog.Any("error", err))
		return nil, fmt.Errorf("%w", boterrors.ToUserError(err))
	}
	s.log.InfoContext(ctx, "link added",
		slog.Int64("chatID", chatID),
		slog.Int64("linkID", l.ID),
		slog.String("url", link.String()),
	)
	return l, nil
}

func (s *Service) DeleteLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error) {
	s.log.DebugContext(ctx, "removing link",
		slog.Int64("chatID", chatID),
		slog.String("url", link.String()),
	)
	l, err := s.client.DeleteLink(ctx, chatID, link)
	if err != nil {
		s.log.ErrorContext(ctx, "delete link", slog.Any("error", err))
		return nil, fmt.Errorf("%w", boterrors.ToUserError(err))
	}
	s.log.InfoContext(ctx, "link removed",
		slog.Int64("chatID", chatID),
		slog.Int64("linkID", l.ID),
		slog.String("url", link.String()),
	)
	return l, nil
}

func (s *Service) AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	s.log.DebugContext(ctx, "adding tag to link",
		slog.Int64("chatID", chatID),
		slog.String("url", linkURL.String()),
		slog.String("tag", tag),
	)

	if err := s.client.AddLinkTag(ctx, chatID, linkURL, tag); err != nil {
		s.log.ErrorContext(ctx, "add link tag", slog.Any("error", err))
		return fmt.Errorf("%w", boterrors.ToUserError(err))
	}

	s.log.InfoContext(ctx, "tag added to link",
		slog.Int64("chatID", chatID),
		slog.String("url", linkURL.String()),
		slog.String("tag", tag),
	)

	return nil
}

func (s *Service) RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	s.log.DebugContext(ctx, "removing tag from link",
		slog.Int64("chatID", chatID),
		slog.String("url", linkURL.String()),
		slog.String("tag", tag),
	)

	if err := s.client.RemoveLinkTag(ctx, chatID, linkURL, tag); err != nil {
		s.log.ErrorContext(ctx, "remove link tag", slog.Any("error", err))
		return fmt.Errorf("%w", boterrors.ToUserError(err))
	}

	s.log.InfoContext(ctx, "tag removed from link",
		slog.Int64("chatID", chatID),
		slog.String("url", linkURL.String()),
		slog.String("tag", tag),
	)

	return nil
}
