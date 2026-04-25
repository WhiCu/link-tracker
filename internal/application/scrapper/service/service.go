package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	srverror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client"
	"go.uber.org/fx"
)

type Client interface {
	SendUpdate(ctx context.Context, update domain.LinkUpdate) error
}

type Storage interface {
	AddChat(ctx context.Context, chatID int64) error
	RemoveChat(ctx context.Context, chatID int64) error
	ChatExists(ctx context.Context, chatID int64) (bool, error)
	GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error)
	AddLink(ctx context.Context, chatID int64, link domain.Link) (*domain.Link, error)
	RemoveLink(ctx context.Context, chatID int64, linkURL url.URL) (*domain.Link, error)
	AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error
	RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error
}

type LinkChecker interface {
	CheckForUpdates(ctx context.Context, link url.URL, since time.Time) (*client.CheckResult, error)
}

type Service struct {
	Scheduler *Scheduler
	client    Client
	storage   Storage
	log       *slog.Logger
}

// RegisterChat implements [server.Service]
func (s *Service) RegisterChat(ctx context.Context, chatID int64) error {
	s.log.DebugContext(ctx, "registering chat", slog.Int64("chatID", chatID))

	if err := s.storage.AddChat(ctx, chatID); err != nil {
		return fmt.Errorf("add chat: %w", err)
	}

	s.log.InfoContext(ctx, "chat registered", slog.Int64("chatID", chatID))

	return nil
}

// DeleteChat implements [server.Service]
func (s *Service) DeleteChat(ctx context.Context, chatID int64) error {
	s.log.DebugContext(ctx, "deleting chat", slog.Int64("chatID", chatID))

	if err := s.storage.RemoveChat(ctx, chatID); err != nil {
		return fmt.Errorf("remove chat: %w", err)
	}

	s.log.InfoContext(ctx, "chat deleted", slog.Int64("chatID", chatID))

	return nil
}

// GetLinks implements [server.Service]
func (s *Service) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	s.log.DebugContext(ctx, "getting links", slog.Int64("chatID", chatID))

	links, err := s.storage.GetLinks(ctx, chatID)
	if err != nil {
		return nil, fmt.Errorf("get links: %w", err)
	}

	s.log.InfoContext(ctx, "links retrieved",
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

	if !IsHostSupported(link.Host) {
		return nil, srverror.ErrHostNotSupported
	}

	link = cleanLink(link)

	if err := s.requireChat(ctx, chatID); err != nil {
		return nil, err
	}

	domainLink := domain.Link{
		URL:           link,
		Tags:          tags,
		Filters:       filters,
		LastCheckedAt: time.Now(),
	}

	added, err := s.storage.AddLink(ctx, chatID, domainLink)
	if err != nil {
		return nil, fmt.Errorf("add link: %w", err)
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

	if err := s.requireChat(ctx, chatID); err != nil {
		return nil, err
	}

	removed, err := s.storage.RemoveLink(ctx, chatID, cleanLink(link))
	if err != nil {
		return nil, fmt.Errorf("remove link: %w", err)
	}

	s.log.InfoContext(ctx, "link removed",
		slog.Int64("chatID", chatID),
		slog.Int64("linkID", removed.ID),
		slog.String("url", link.String()),
	)

	return removed, nil
}

// AddLinkTag implements [server.Service]
func (s *Service) AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	s.log.DebugContext(ctx, "adding tag to link",
		slog.Int64("chatID", chatID),
		slog.String("url", linkURL.String()),
		slog.String("tag", tag),
	)

	if err := s.requireChat(ctx, chatID); err != nil {
		return err
	}

	if err := s.storage.AddLinkTag(ctx, chatID, cleanLink(linkURL), tag); err != nil {
		return fmt.Errorf("add link tag: %w", err)
	}

	s.log.InfoContext(ctx, "tag added to link",
		slog.Int64("chatID", chatID),
		slog.String("url", linkURL.String()),
		slog.String("tag", tag),
	)

	return nil
}

// RemoveLinkTag implements [server.Service]
func (s *Service) RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	s.log.DebugContext(ctx, "removing tag from link",
		slog.Int64("chatID", chatID),
		slog.String("url", linkURL.String()),
		slog.String("tag", tag),
	)

	if err := s.requireChat(ctx, chatID); err != nil {
		return err
	}

	if err := s.storage.RemoveLinkTag(ctx, chatID, cleanLink(linkURL), tag); err != nil {
		return fmt.Errorf("remove link tag: %w", err)
	}

	s.log.InfoContext(ctx, "tag removed from link",
		slog.Int64("chatID", chatID),
		slog.String("url", linkURL.String()),
		slog.String("tag", tag),
	)

	return nil
}

func (s *Service) requireChat(ctx context.Context, chatID int64) error {
	exists, err := s.storage.ChatExists(ctx, chatID)
	if err != nil {
		return fmt.Errorf("chat exists: %w", err)
	}

	if !exists {
		return srverror.ErrChatNotFound
	}

	return nil
}

func cleanLink(link url.URL) url.URL {
	return url.URL{
		Scheme: link.Scheme,
		Host:   link.Host,
		Path:   link.Path,
	}
}

func New(
	appCtx context.Context,
	cfg config.ScrapperServiceConfig,
	log *slog.Logger,
	lc fx.Lifecycle,
	client Client,
	strategy UpdateStrategy,
	storage Storage,
	schedulerStorage SchedulerStorage,
	checker LinkChecker,
) (*Service, error) {
	scheduler, err := NewScheduler(appCtx, cfg.Scheduler, log.WithGroup("scheduler"), schedulerStorage, checker, client, strategy)
	if err != nil {
		return nil, fmt.Errorf("create scheduler: %w", err)
	}

	svc := &Service{
		Scheduler: scheduler,
		client:    client,
		storage:   storage,
		log:       log,
	}

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			svc.Scheduler.Start()
			go strategy.Run(appCtx)
			log.Info("scheduler started")
			return nil
		},
		OnStop: func(_ context.Context) error {
			log.Info("scheduler stopping")
			return svc.Scheduler.Stop()
		},
	})

	return svc, nil
}
