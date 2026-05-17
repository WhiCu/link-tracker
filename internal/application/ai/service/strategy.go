package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Settings struct {
	StopWords       []string
	ExcludedAuthors []string
	MinLength       int
	Threshold       int
}

type SimpleUpdateStrategy struct {
	client   Client
	settings Settings
}

func NewStubStrategy(client Client, settings Settings) *SimpleUpdateStrategy {
	return &SimpleUpdateStrategy{
		client:   client,
		settings: settings,
	}
}

func (s *SimpleUpdateStrategy) SendUpdate(ctx context.Context, rawUpdate domain.RawLinkUpdate) error {
	processedUpdate, ok := s.processUpdate(ctx, rawUpdate)
	if !ok {
		return nil
	}
	if err := s.client.SendUpdate(ctx, processedUpdate); err != nil {
		return fmt.Errorf("failed to send update: %w", err)
	}
	return nil
}

func (s *SimpleUpdateStrategy) processUpdate(_ context.Context, rawUpdate domain.RawLinkUpdate) (domain.ProcessedLinkUpdate, bool) {
	desc := rawUpdate.Description

	// FR-3: фильтрация по исключённым авторам
	if slices.Contains(s.settings.ExcludedAuthors, rawUpdate.Author) {
		return domain.ProcessedLinkUpdate{}, false
	}

	// FR-4: фильтрация по минимальной длине
	if len(desc) < s.settings.MinLength {
		return domain.ProcessedLinkUpdate{}, false
	}

	// FR-2: фильтрация по стоп-словам
	descLower := strings.ToLower(desc)
	for _, word := range s.settings.StopWords {
		if strings.Contains(descLower, strings.ToLower(word)) {
			return domain.ProcessedLinkUpdate{}, false
		}
	}

	// FR-5: суммаризация длинных обновлений
	if len(desc) > s.settings.Threshold {
		desc = desc[:s.settings.Threshold] + "..."
	}

	update, err := domain.NewProcessedLinkUpdate(rawUpdate.ID, rawUpdate.URL, "HIGH", desc, rawUpdate.TgChatIDs)
	if err != nil {
		return domain.ProcessedLinkUpdate{}, false
	}

	return update, true
}
