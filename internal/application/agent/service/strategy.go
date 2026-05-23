package service

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type SimpleUpdateStrategy struct {
	client   Client
	grouper  *Grouper
	settings config.FilterConfig
	log      *slog.Logger
}

func NewStrategy(client Client, settings config.FilterConfig, grouper *Grouper, log *slog.Logger) *SimpleUpdateStrategy {
	log.Debug("AI settings",
		slog.String("stop_words", strings.Join(settings.StopWords, ",")),
		slog.String("excluded_authors", strings.Join(settings.ExcludedAuthors, ",")),
		slog.Int("min_length", settings.MinLength),
	)
	return &SimpleUpdateStrategy{
		client:   client,
		grouper:  grouper,
		settings: settings,
		log:      log,
	}
}

func (s *SimpleUpdateStrategy) SendUpdate(_ context.Context, rawUpdate domain.RawLinkUpdate) error {
	ok := s.processUpdate(rawUpdate)
	if !ok {
		return nil
	}
	s.log.Info("adding update to grouper",
		slog.Int64("link_id", rawUpdate.ID),
		slog.String("url", rawUpdate.URL.String()),
	)
	s.grouper.Add(rawUpdate)
	return nil
}

func (s *SimpleUpdateStrategy) processUpdate(rawUpdate domain.RawLinkUpdate) bool {
	desc := rawUpdate.Description
	descLower := strings.ToLower(desc)

	if slices.Contains(s.settings.ExcludedAuthors, rawUpdate.Author) {
		s.log.Debug("skipping update from excluded author",
			slog.Int64("link_id", rawUpdate.ID),
			slog.String("author", rawUpdate.Author),
		)
		return false
	}

	if slices.Contains(s.settings.StopURLs, rawUpdate.URL.String()) {
		s.log.Debug("skipping update with stop URL",
			slog.Int64("link_id", rawUpdate.ID),
			slog.String("url", rawUpdate.URL.String()),
		)
		return false
	}

	if len(desc) < s.settings.MinLength {
		s.log.Debug("skipping update with short description",
			slog.Int64("link_id", rawUpdate.ID),
			slog.Int("description_length", len(desc)),
		)
		return false
	}

	for _, word := range s.settings.StopWords {
		if strings.Contains(descLower, strings.ToLower(word)) {
			s.log.Debug("skipping update with stop word",
				slog.Int64("link_id", rawUpdate.ID),
				slog.String("word", word),
			)
			return false
		}
	}

	s.log.Debug("processing update",
		slog.Int64("link_id", rawUpdate.ID),
		slog.String("url", rawUpdate.URL.String()),
	)
	return true
}
