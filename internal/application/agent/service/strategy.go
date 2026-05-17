package service

import (
	"context"
	"fmt"
	"log/slog"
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
	client     Client
	settings   Settings
	summarizer Summarizer
	log        *slog.Logger
}

func NewStrategy(client Client, settings Settings, summarizer Summarizer, log *slog.Logger) *SimpleUpdateStrategy {
	log.Debug("AI settings",
		slog.String("stop_words", strings.Join(settings.StopWords, ",")),
		slog.String("excluded_authors", strings.Join(settings.ExcludedAuthors, ",")),
		slog.Int("min_length", settings.MinLength),
		slog.Int("threshold", settings.Threshold),
	)
	return &SimpleUpdateStrategy{
		client:     client,
		settings:   settings,
		summarizer: summarizer,
		log:        log,
	}
}

func (s *SimpleUpdateStrategy) SendUpdate(ctx context.Context, rawUpdate domain.RawLinkUpdate) error {
	processedUpdate, ok, err := s.processUpdate(ctx, rawUpdate)
	if err != nil {
		return fmt.Errorf("failed to process update: %w", err)
	}
	if !ok {
		return nil
	}
	if sendErr := s.client.SendUpdate(ctx, processedUpdate); sendErr != nil {
		return fmt.Errorf("failed to send update: %w", sendErr)
	}
	return nil
}

func (s *SimpleUpdateStrategy) processUpdate(ctx context.Context, rawUpdate domain.RawLinkUpdate) (domain.ProcessedLinkUpdate, bool, error) {
	desc := rawUpdate.Description

	// FR-3: фильтрация по исключённым авторам
	if slices.Contains(s.settings.ExcludedAuthors, rawUpdate.Author) {
		return domain.ProcessedLinkUpdate{}, false, nil
	}

	// FR-4: фильтрация по минимальной длине
	if len(desc) < s.settings.MinLength {
		return domain.ProcessedLinkUpdate{}, false, nil
	}

	// FR-2: фильтрация по стоп-словам
	descLower := strings.ToLower(desc)
	for _, word := range s.settings.StopWords {
		if strings.Contains(descLower, strings.ToLower(word)) {
			return domain.ProcessedLinkUpdate{}, false, nil
		}
	}

	// FR-5: суммаризация длинных обновлений
	if len(desc) > s.settings.Threshold {
		s.log.Debug("Update description is long, summarizing...")
		summarized, summarizeErr := s.summarizer.Summarize(ctx, desc)
		if summarizeErr != nil {
			s.log.Error("Failed to summarize update, using original description", "error", summarizeErr)
			return domain.ProcessedLinkUpdate{}, false, fmt.Errorf("summarize update: %w", summarizeErr)
		}
		desc = summarized

		if len(desc) > s.settings.Threshold {
			desc = desc[:s.settings.Threshold] + "..."
		}
		s.log.Debug("Summarization completed", "original_length", len(rawUpdate.Description), "summarized_length", len(desc))
	}

	update, err := domain.NewProcessedLinkUpdate(rawUpdate.ID, rawUpdate.URL, "HIGH", desc, rawUpdate.TgChatIDs)
	if err != nil {
		s.log.Error("Failed to create processed update", "error", err)
		return domain.ProcessedLinkUpdate{}, false, nil
	}

	return update, true, nil
}
