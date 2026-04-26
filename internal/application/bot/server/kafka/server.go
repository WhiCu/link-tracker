package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"

	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/watermill"
)

type Service interface {
	SendUpdate(ctx context.Context, update domain.LinkUpdate) error
}

type Server struct {
	log    *slog.Logger
	router *message.Router
}

func New(ctx context.Context, cfg config.KafkaConfig, log *slog.Logger, service Service) (*Server, error) {
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("create kafka server: empty brokers list")
	}

	h := &handlers{service: service, log: log}

	logger := watermill.NewWatermillLogger(log)

	router, err := watermill.NewWatermillRouter(logger)
	if err != nil {
		return nil, fmt.Errorf("create watermill router: %w", err)
	}

	avroMarshaler, err := watermill.NewAvroMarshaler(ctx, cfg.SchemaRegistryURL)
	if err != nil {
		return nil, fmt.Errorf("create avro marshaler: %w", err)
	}

	dedup, err := watermill.NewDeduplicationMiddleware(watermill.DeduplicationConfig{
		Enabled:     cfg.Deduplication.Enabled,
		Timeout:     cfg.Deduplication.Timeout,
		CacheTTL:    cfg.Deduplication.CacheTTL,
		NumCounters: cfg.Deduplication.NumCounters,
		MaxCost:     cfg.Deduplication.MaxCost,
		BufferItems: cfg.Deduplication.BufferItems,
	})
	if err != nil {
		return nil, fmt.Errorf("create deduplication middleware: %w", err)
	}

	retry := watermill.NewRetryMiddleware(logger, watermill.RetryConfig{
		MaxRetries:      cfg.Relay.MaxRetries,
		Multiplier:      cfg.Relay.Multiplier,
		MaxInterval:     cfg.Relay.MaxInterval,
		InitialInterval: cfg.Relay.InitialInterval,
		DLQTopic:        cfg.DLQTopic,
	})

	dlq, err := watermill.NewDLQMiddleware(
		logger,
		cfg.DLQTopic,
		cfg.Brokers...,
	)
	if err != nil {
		return nil, fmt.Errorf("create dlq middleware: %w", err)
	}

	eventProcessor, err := watermill.NewWatermillHandlers(
		router,
		logger,
		cfg.Topic,
		watermill.NewKafkaSubscriberFactory(logger, cfg.Brokers...),
		avroMarshaler,
		dedup, retry, dlq,
	)
	if err != nil {
		return nil, fmt.Errorf("create event processor: %w", err)
	}

	if err = eventProcessor.AddHandlers(
		cqrs.NewEventHandler("HandleLinkUpdate", h.handleLinkUpdate),
	); err != nil {
		return nil, fmt.Errorf("add event handlers: %w", err)
	}

	return &Server{log: log, router: router}, nil
}

func (s *Server) Run(ctx context.Context) error {
	s.log.Info("kafka consumer starting")

	if err := s.router.Run(ctx); err != nil {
		return fmt.Errorf("run kafka router: %w", err)
	}

	return nil
}

func (s *Server) Close() error {
	if s.router == nil {
		return nil
	}

	if err := s.router.Close(); err != nil {
		return fmt.Errorf("close router: %w", err)
	}

	return nil
}

type handlers struct {
	service Service
	log     *slog.Logger
}

func (h *handlers) handleLinkUpdate(ctx context.Context, event *watermill.LinkUpdateEvent) error {
	if event.URL == "" {
		h.log.ErrorContext(ctx, "link update event has empty url, skipping",
			slog.Int64("link_id", event.ID),
		)

		return watermill.NewNonRetryableError(errors.New("link update event has empty url"))
	}

	parsedURL, err := url.Parse(event.URL)
	if err != nil {
		h.log.ErrorContext(ctx, "failed to parse update url, skipping",
			slog.Int64("link_id", event.ID),
			slog.String("url", event.URL),
			slog.String("error", err.Error()),
		)

		return watermill.NewNonRetryableError(errors.New("failed to parse update url"))
	}

	update, err := domain.NewLinkUpdate(
		event.ID,
		*parsedURL,
		event.Description,
		event.TgChatIds,
	)
	if err != nil {
		h.log.ErrorContext(ctx, "invalid link update event data, skipping",
			slog.Int64("link_id", event.ID),
			slog.String("url", event.URL),
			slog.String("error", err.Error()),
		)

		return watermill.NewNonRetryableError(err)
	}

	if err = h.service.SendUpdate(ctx, update); err != nil {
		return fmt.Errorf("send update: %w", err)
	}

	h.log.InfoContext(ctx, "link update processed",
		slog.Int64("linkID", event.ID),
		slog.Int("chats", len(event.TgChatIds)),
	)

	return nil
}
