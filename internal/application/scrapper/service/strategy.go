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

func (s *SimpleUpdateStrategy) SendAndMarkChecked(ctx context.Context, updates []domain.RawLinkUpdate, linkURL url.URL) error {
	for _, u := range updates {
		if err := s.client.SendUpdate(ctx, u); err != nil {
			return fmt.Errorf("failed to send update: %w", err)
		}
	}
	if err := s.storage.UpdateLinkLastChecked(ctx, linkURL); err != nil {
		return fmt.Errorf("failed to update link last checked: %w", err)
	}
	return nil
}

func (s *SimpleUpdateStrategy) Run(_ context.Context) {}

type OutboxStorage interface {
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	Publish(ctx context.Context, topic string, payload []byte) error
	UpdateLinkLastChecked(ctx context.Context, linkURL url.URL) error
	FetchPendingEvents(ctx context.Context, limit int) ([]outbox.Event, error)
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

func (s *OutboxUpdateStrategy) SendAndMarkChecked(ctx context.Context, updates []domain.RawLinkUpdate, linkURL url.URL) error {
	if err := s.storage.RunInTransaction(ctx, func(ctx context.Context) error {
		s.log.Debug("outbox strategy: publishing updates", slog.Int("count", len(updates)), slog.String("link", linkURL.String()))
		for _, u := range updates {
			payload, err := json.Marshal(u)
			if err != nil {
				return fmt.Errorf("marshal update: %w", err)
			}
			if publisherr := s.storage.Publish(ctx, s.topic, payload); publisherr != nil {
				return fmt.Errorf("publish update to outbox: %w", publisherr)
			}
		}
		if err := s.storage.UpdateLinkLastChecked(ctx, linkURL); err != nil {
			return fmt.Errorf("failed to update link last checked: %w", err)
		}
		s.log.Debug("outbox strategy: published updates and marked checked", slog.Int("count", len(updates)), slog.String("link", linkURL.String()))
		return nil

	}); err != nil {
		return fmt.Errorf("run in transaction: %w", err)
	}
	return nil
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
	s.log.Debug("outbox relay: fetched events", slog.Int("count", len(events)))
	if len(events) == 0 {
		return nil
	}

	successIDs := make([]int64, 0, len(events))
	for _, e := range events {
		var update domain.RawLinkUpdate
		if unmarshalerr := json.Unmarshal(e.Payload, &update); unmarshalerr != nil {
			s.log.Error("outbox: failed to unmarshal event, skipping",
				slog.Int64("json", e.ID),
				slog.String("payload", string(e.Payload)),
				slog.Any("error", unmarshalerr),
			)
			continue
		}

		if senderr := s.client.SendUpdate(ctx, update); senderr != nil {
			s.log.Error("outbox: failed to send update",
				slog.Int64("id", e.ID),
				slog.Any("error", senderr),
			)
			continue
		}
		successIDs = append(successIDs, e.ID)
	}

	if len(successIDs) == 0 {
		return nil
	}

	if markerr := s.storage.MarkEventsProcessed(ctx, successIDs); markerr != nil {
		return fmt.Errorf("mark events processed: %w", markerr)
	}

	s.log.Debug("outbox relay: processed events", slog.Int("count", len(successIDs)))
	return nil
}
