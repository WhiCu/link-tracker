package service

import (
	"log/slog"
	"slices"

	"github.com/go-co-op/gocron/v2"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

var availableHosts = []string{
	"github.com",
	"stackoverflow.com",
}

func IsHostSupported(host string) bool {
	return slices.Contains(availableHosts, host)
}

type Scheduler struct {
	scheduler gocron.Scheduler
	cfg       config.SchedulerConfig
	storage   Storage
	checker   LinkChecker
	client    Client
	log       *slog.Logger
}

func NewScheduler(cfg config.SchedulerConfig, log *slog.Logger, storage Storage, checker LinkChecker, client Client) (*Scheduler, error) {
	s, err := gocron.NewScheduler()
	if err != nil {
		return nil, err
	}

	sched := &Scheduler{
		scheduler: s,
		storage:   storage,
		checker:   checker,
		client:    client,
		log:       log,
		cfg:       cfg,
	}

	_, err = s.NewJob(
		gocron.DurationJob(cfg.Interval),
		gocron.NewTask(sched.task),
	)
	if err != nil {
		return nil, err
	}

	return sched, nil
}

func (s *Scheduler) Start() {
	s.scheduler.Start()
}

func (s *Scheduler) Stop() error {
	return s.scheduler.StopJobs()
}
