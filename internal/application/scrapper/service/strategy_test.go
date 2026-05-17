package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain/outbox"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

func TestSimpleUpdateStrategy_SendAndMarkChecked(t *testing.T) {
	ctx := context.Background()
	mockClient := mocks.NewClient(t)
	mockStorage := mocks.NewSchedulerStorage(t)
	strategy := NewSimpleUpdateStrategy(mockClient, mockStorage)

	linkURL := url.URL{Scheme: "https", Host: "github.com"}
	rawUpdate := domain.RawLinkUpdate{ID: 1, Author: "author"}
	updates := []domain.RawLinkUpdate{rawUpdate}

	t.Run("success", func(t *testing.T) {
		mockClient.EXPECT().SendUpdate(ctx, rawUpdate).Return(nil).Once()
		mockStorage.EXPECT().UpdateLinkLastChecked(ctx, linkURL).Return(nil).Once()

		err := strategy.SendAndMarkChecked(ctx, updates, linkURL)
		assert.NoError(t, err)
	})

	t.Run("client error stops execution", func(t *testing.T) {
		mockClient.EXPECT().SendUpdate(ctx, updates[0]).Return(errors.New("fail")).Once()

		err := strategy.SendAndMarkChecked(ctx, updates, linkURL)
		assert.Error(t, err)
	})
}

func TestOutboxUpdateStrategy_SendAndMarkChecked(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	mockStorage := mocks.NewOutboxStorage(t)
	mockClient := mocks.NewClient(t)
	cfg := config.KafkaConfig{Topic: "test-topic", Relay: config.RelayConfig{Interval: time.Second, BatchSize: 10}}

	strategy, _ := NewOutboxUpdateStrategy(log, mockClient, mockStorage, cfg)
	linkURL := url.URL{Scheme: "https", Host: "github.com"}
	rawUpdate := domain.RawLinkUpdate{ID: 1, Author: "author"}
	updates := []domain.RawLinkUpdate{rawUpdate}
	payload, _ := json.Marshal(updates[0])

	t.Run("success inside transaction", func(t *testing.T) {
		mockStorage.EXPECT().RunInTransaction(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).Once()

		mockStorage.EXPECT().Publish(mock.Anything, "test-topic", payload).Return(nil).Once()
		mockStorage.EXPECT().UpdateLinkLastChecked(mock.Anything, linkURL).Return(nil).Once()

		err := strategy.SendAndMarkChecked(context.Background(), updates, linkURL)
		assert.NoError(t, err)
	})
}

func TestOutboxUpdateStrategy_Relay(t *testing.T) {
	t.Run("processes only successful sends", func(t *testing.T) {
		log := slog.New(slog.NewTextHandler(io.Discard, nil))
		mockStorage := mocks.NewOutboxStorage(t)
		mockClient := mocks.NewClient(t)
		cfg := config.KafkaConfig{Relay: config.RelayConfig{Interval: time.Millisecond, BatchSize: 2}}
		strategy, _ := NewOutboxUpdateStrategy(log, mockClient, mockStorage, cfg)

		testURL := url.URL{Scheme: "https", Host: "github.com"}
		testChats := []int64{123}

		u1, err := domain.NewRawLinkUpdate(1, testURL, "author-1", "update 1", testChats)
		if err != nil {
			t.Fatalf("failed to create raw link update 1: %v", err)
		}
		p1, _ := json.Marshal(u1)

		u2, err := domain.NewRawLinkUpdate(2, testURL, "author-2", "update 2", testChats)
		if err != nil {
			t.Fatalf("failed to create raw link update 2: %v", err)
		}
		p2, _ := json.Marshal(u2)

		events := []outbox.Event{
			{ID: 100, Payload: p1},
			{ID: 200, Payload: p2},
		}

		mockStorage.EXPECT().FetchPendingEvents(mock.Anything, 2).Return(events, nil).Once()

		mockClient.EXPECT().SendUpdate(mock.Anything, mock.MatchedBy(func(u domain.RawLinkUpdate) bool {
			return u.ID == 1
		})).Return(nil).Once()

		mockClient.EXPECT().SendUpdate(mock.Anything, mock.MatchedBy(func(u domain.RawLinkUpdate) bool {
			return u.ID == 2
		})).Return(errors.New("kafka down")).Once()

		mockStorage.EXPECT().MarkEventsProcessed(mock.Anything, []int64{100}).Return(nil).Once()

		err = strategy.relay(context.Background())
		assert.NoError(t, err)
	})
}

func TestOutboxUpdateStrategy_Run_Integration(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	mockStorage := mocks.NewOutboxStorage(t)
	cfg := config.KafkaConfig{Relay: config.RelayConfig{Interval: 5 * time.Millisecond, BatchSize: 1}}
	strategy, _ := NewOutboxUpdateStrategy(log, mocks.NewClient(t), mockStorage, cfg)

	ctx, cancel := context.WithCancel(context.Background())

	mockStorage.EXPECT().FetchPendingEvents(mock.Anything, 1).Return([]outbox.Event{}, nil)

	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	strategy.Run(ctx)
}
