package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain/outbox"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type SimpleUpdateStrategy struct {
	client  Client
	storage SchedulerStorage
}

func NewSimpleUpdateStrategy(client Client, storage SchedulerStorage) *SimpleUpdateStrategy {
	return &SimpleUpdateStrategy{
		client:  client,
		storage: storage,
	}
}

func (s *SimpleUpdateStrategy) SendAndMarkChecked(ctx context.Context, updates []domain.LinkUpdate, linkURL url.URL) error {
	for _, u := range updates {
		if err := s.client.SendUpdate(ctx, u); err != nil {
			return err
		}
	}
	return s.storage.UpdateLinkLastChecked(ctx, linkURL)
}

func (s *SimpleUpdateStrategy) Run(ctx context.Context) {}

type OutboxStorage interface {
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	Publish(ctx context.Context, topic string, payload []byte) error
	UpdateLinkLastChecked(ctx context.Context, linkURL url.URL) error
	FetchPendingEvents(ctx context.Context, limit int) ([]outbox.OutboxEvent, error)
	MarkEventsProcessed(ctx context.Context, ids []int64) error
}

type OutboxUpdateStrategy struct {
	topic         string
	client        Client
	storage       OutboxStorage
	relayInterval time.Duration
	batchSize     int
	log           *slog.Logger
}

func NewOutboxUpdateStrategy(
	log *slog.Logger,
	client Client,
	storage OutboxStorage,
	cfg config.KafkaConfig,
) (*OutboxUpdateStrategy, error) {
	if cfg.Relay.Interval <= 0 || cfg.Relay.BatchSize <= 0 {
		return nil, errors.New("invalid outbox relay configuration: interval and batch size must be greater than zero")
	}
	return &OutboxUpdateStrategy{
		topic:         cfg.Topic,
		client:        client,
		storage:       storage,
		relayInterval: cfg.Relay.Interval,
		batchSize:     cfg.Relay.BatchSize,
		log:           log,
	}, nil
}

func (s *OutboxUpdateStrategy) SendAndMarkChecked(ctx context.Context, updates []domain.LinkUpdate, linkURL url.URL) error {
	return s.storage.RunInTransaction(ctx, func(ctx context.Context) error {
		s.log.Debug("outbox strategy: publishing updates", slog.Int("count", len(updates)), slog.String("link", linkURL.String()))
		for _, u := range updates {
			payload, err := json.Marshal(u)
			if err != nil {
				return fmt.Errorf("marshal update: %w", err)
			}
			if err := s.storage.Publish(ctx, s.topic, payload); err != nil {
				return err
			}
		}
		if err := s.storage.UpdateLinkLastChecked(ctx, linkURL); err != nil {
			return err
		}
		s.log.Debug("outbox strategy: published updates and marked checked", slog.Int("count", len(updates)), slog.String("link", linkURL.String()))
		return nil

	})
}

func (s *OutboxUpdateStrategy) Run(ctx context.Context) {
	ticker := time.NewTicker(s.relayInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.relay(ctx); err != nil {
				s.log.Error("outbox relay failed", slog.Any("error", err))
			}
		}
	}
}

func (s *OutboxUpdateStrategy) relay(ctx context.Context) error {
	s.log.Debug("outbox relay: fetching pending events")
	events, err := s.storage.FetchPendingEvents(ctx, s.batchSize)
	if err != nil {
		return fmt.Errorf("fetch pending events: %w", err)
	}
	if len(events) == 0 {
		return nil
	}

	successIDs := make([]int64, 0, len(events))
	var update domain.LinkUpdate
	for _, e := range events {
		if err := json.Unmarshal(e.Payload, &update); err != nil {
			s.log.Error("outbox: failed to unmarshal event, skipping",
				slog.Int64("json", e.ID),
				slog.Any("error", err),
			)
			continue
		}

		if err := s.client.SendUpdate(ctx, update); err != nil {
			s.log.Error("outbox: failed to send update",
				slog.Int64("id", e.ID),
				slog.Any("error", err),
			)
			continue
		}
		successIDs = append(successIDs, e.ID)
	}

	if len(successIDs) == 0 {
		return nil
	}

	if err := s.storage.MarkEventsProcessed(ctx, successIDs); err != nil {
		return fmt.Errorf("mark events processed: %w", err)
	}

	s.log.Debug("outbox relay: processed events", slog.Int("count", len(successIDs)))
	return nil
}
