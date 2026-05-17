package service

import (
	"context"
	"fmt"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/agent/server"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Client interface {
	SendUpdate(ctx context.Context, update domain.ProcessedLinkUpdate) error
}

type Strategy interface {
	SendUpdate(ctx context.Context, update domain.RawLinkUpdate) error
}

type Service struct {
	strategy Strategy
	log      *slog.Logger
}

var _ server.Service = (*Service)(nil)

func New(strategy Strategy, log *slog.Logger) *Service {
	return &Service{
		strategy: strategy,
		log:      log,
	}
}

func (s *Service) SendUpdate(ctx context.Context, update domain.RawLinkUpdate) error {
	s.log.DebugContext(ctx, "sending raw update to client",
		slog.Int64("linkID", update.ID),
	)
	if stratErr := s.strategy.SendUpdate(ctx, update); stratErr != nil {
		return fmt.Errorf("send update: %w", stratErr)
	}
	return nil
}
