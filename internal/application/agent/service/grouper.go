package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/go-co-op/gocron/v2"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

const defaultFlushTimeout = 2 * time.Minute

const (
	lowPriorityWeight    = 1
	mediumPriorityWeight = 2
	highPriorityWeight   = 3
)

var priorityWeight = map[domain.Priority]int{
	domain.LowPriority:    lowPriorityWeight,
	domain.MediumPriority: mediumPriorityWeight,
	domain.HighPriority:   highPriorityWeight,
}

type Client interface {
	SendUpdate(ctx context.Context, update domain.ProcessedLinkUpdate) error
}

type Summarizer interface {
	Summarize(ctx context.Context, text string) string
}

type Grouper struct {
	client      Client
	summarizer  Summarizer
	prioritizer Prioritizer

	scheduler gocron.Scheduler

	buffer map[int64][]domain.RawLinkUpdate
	mu     sync.Mutex
	log    *slog.Logger
}

func NewGrouper(
	ctx context.Context,
	client Client,
	summarizer Summarizer,
	prioritizer Prioritizer,
	log *slog.Logger,
	cfg config.GroupingConfig,
) (*Grouper, error) {
	s, err := gocron.NewScheduler()
	if err != nil {
		return nil, fmt.Errorf("create scheduler: %w", err)
	}
	g := &Grouper{
		client:      client,
		summarizer:  summarizer,
		prioritizer: prioritizer,
		scheduler:   s,
		buffer:      make(map[int64][]domain.RawLinkUpdate),
		log:         log,
	}

	_, err = s.NewJob(
		gocron.DurationJob(time.Duration(cfg.WindowMs)*time.Millisecond),
		gocron.NewTask(g.Flush, ctx),
	)
	if err != nil {
		return nil, fmt.Errorf("create scheduler job: %w", err)
	}

	return g, nil
}

func (g *Grouper) Add(update domain.RawLinkUpdate) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.log.Debug("adding update to buffer",
		slog.Int("len", len(g.buffer)),
		slog.Int64("link_id", update.ID),
		slog.String("url", update.URL.String()),
		slog.Any("chat_ids", update.TgChatIDs),
	)
	for _, chatID := range update.TgChatIDs {
		g.buffer[chatID] = append(g.buffer[chatID], update)
	}
}

func (g *Grouper) Flush(ctx context.Context) {
	g.mu.Lock()
	if len(g.buffer) == 0 {
		g.mu.Unlock()
		return
	}
	currentBuffer := g.buffer
	g.buffer = make(map[int64][]domain.RawLinkUpdate)
	g.mu.Unlock()

	var wg sync.WaitGroup
	for chatID, updates := range currentBuffer {
		wg.Go(func() {
			chatCtx, cancel := context.WithTimeout(ctx, defaultFlushTimeout)
			defer cancel()

			p, err := g.processUpdates(chatCtx, chatID, updates)

			if err != nil {
				g.log.Error("failed to process updates", slog.Int64("chatID", chatID), slog.Any("error", err))
				return
			}

			if sendErr := g.client.SendUpdate(chatCtx, p); sendErr != nil {
				g.log.Error("failed to send update", slog.Int64("chatID", chatID), slog.Any("error", sendErr))
			}
		})
	}
	wg.Wait()
}

func (g *Grouper) Start() {
	g.scheduler.Start()
}

func (g *Grouper) Stop() error {
	if err := g.scheduler.StopJobs(); err != nil {
		return fmt.Errorf("stop scheduler jobs: %w", err)
	}
	return nil
}

func (g *Grouper) processUpdates(ctx context.Context, chatID int64, updates []domain.RawLinkUpdate) (domain.ProcessedLinkUpdate, error) {
	if len(updates) == 1 {
		return g.sendSingle(ctx, chatID, updates[0])
	}
	return g.sendGroup(ctx, chatID, updates)
}

func (g *Grouper) sendGroup(ctx context.Context, chatID int64, updates []domain.RawLinkUpdate) (domain.ProcessedLinkUpdate, error) {
	g.log.Debug("processing group of updates",
		slog.Int64("chat_id", chatID),
		slog.Int("group_size", len(updates)),
	)
	var descBuilder strings.Builder
	maxPriority := domain.LowPriority
	for i, u := range updates {
		fmt.Fprintf(&descBuilder, "%d. %s\n", i+1, u.Description)
		prio := g.prioritizer.Priority(u.Description)
		if priorityWeight[prio] > priorityWeight[maxPriority] {
			maxPriority = prio
		}
	}
	desc := g.summarizer.Summarize(ctx, descBuilder.String())

	processedUpdate, err := domain.NewProcessedLinkUpdate(updates[0].ID, updates[0].URL, maxPriority, desc, []int64{chatID})
	if err != nil {
		g.log.Error("Failed to create processed update", "error", err)
		return domain.ProcessedLinkUpdate{}, fmt.Errorf("create processed update: %w", err)
	}
	return processedUpdate, nil
}

func (g *Grouper) sendSingle(ctx context.Context, chatID int64, update domain.RawLinkUpdate) (domain.ProcessedLinkUpdate, error) {
	desc := update.Description

	desc = g.summarizer.Summarize(ctx, desc)

	priority := g.prioritizer.Priority(desc)

	processedUpdate, err := domain.NewProcessedLinkUpdate(update.ID, update.URL, priority, desc, []int64{chatID})
	if err != nil {
		g.log.Error("Failed to create processed update", "error", err)
		return domain.ProcessedLinkUpdate{}, fmt.Errorf("create processed update: %w", err)
	}
	return processedUpdate, nil
}
