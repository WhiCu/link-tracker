package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"slices"

	"github.com/go-co-op/gocron/v2"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/metrics"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

var availableHosts = []string{
	"github.com",
	"stackoverflow.com",
}

func IsHostSupported(host string) bool {
	return slices.Contains(availableHosts, host)
}

type UpdateStrategy interface {
	SendAndMarkChecked(ctx context.Context, updates []domain.RawLinkUpdate, linkURL url.URL) error
	Run(ctx context.Context)
}

type SchedulerStorage interface {
	GetLinksToCheck(ctx context.Context, pageSize int, fn func(chatLinks map[int64][]domain.Link) error) error
	UpdateLinkLastChecked(ctx context.Context, linkURL url.URL) error
}

type Scheduler struct {
	scheduler gocron.Scheduler
	ctx       context.Context
	cfg       config.SchedulerConfig
	storage   SchedulerStorage
	checker   LinkChecker
	client    Client
	strategy  UpdateStrategy
	log       *slog.Logger
	metrics   *metrics.ScrapperMetrics
}

func NewScheduler(
	ctx context.Context,
	cfg config.SchedulerConfig,
	log *slog.Logger,
	storage SchedulerStorage,
	checker LinkChecker,
	client Client,
	strategy UpdateStrategy,
	metrics *metrics.ScrapperMetrics,
) (*Scheduler, error) {
	s, err := gocron.NewScheduler()
	if err != nil {
		return nil, fmt.Errorf("create scheduler: %w", err)
	}

	sched := &Scheduler{
		scheduler: s,
		ctx:       ctx,
		storage:   storage,
		checker:   newMetricsLinkChecker(checker, metrics),
		client:    client,
		log:       log,
		cfg:       cfg,
		strategy:  strategy,
		metrics:   metrics,
	}

	_, err = s.NewJob(
		gocron.DurationJob(cfg.Interval),
		gocron.NewTask(sched.task),
	)
	if err != nil {
		return nil, fmt.Errorf("create scheduler job: %w", err)
	}

	return sched, nil
}

func (s *Scheduler) Start() {
	s.scheduler.Start()
}

func (s *Scheduler) Stop() error {
	if err := s.scheduler.StopJobs(); err != nil {
		return fmt.Errorf("stop scheduler jobs: %w", err)
	}

	return nil
}
