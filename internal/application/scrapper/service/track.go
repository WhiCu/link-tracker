package service

import (
	"context"
	"log/slog"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func (s *Scheduler) task() {
	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.ClientTimeout)
	defer cancel()
	s.log.Debug("scheduler: checking links for updates")

	chatLinks, err := s.storage.GetAllChatLinks(ctx)
	if err != nil {
		s.log.Error("scheduler: failed to get tracked links", slog.Any("error", err))
		return
	}

	urlMap := s.groupLinksByURL(chatLinks)

	for _, t := range urlMap {
		s.processTracked(ctx, t)
	}

	s.log.Debug("scheduler: check complete")
}

type tracked struct {
	link          domain.Link
	chatIDs       []int64
	lastCheckedAt map[int64]time.Time
}

func (s *Scheduler) groupLinksByURL(chatLinks map[int64][]domain.Link) map[string]*tracked {
	total := 0
	for _, links := range chatLinks {
		total += len(links)
	}
	urlMap := make(map[string]*tracked, total)

	for chatID, links := range chatLinks {
		for _, link := range links {
			key := link.URL.String()
			if t, ok := urlMap[key]; ok {
				t.chatIDs = append(t.chatIDs, chatID)
				t.lastCheckedAt[chatID] = link.LastCheckedAt
				if link.LastCheckedAt.Before(t.link.LastCheckedAt) {
					t.link = link
				}
			} else {
				urlMap[key] = &tracked{
					link:    link,
					chatIDs: []int64{chatID},
					lastCheckedAt: map[int64]time.Time{
						chatID: link.LastCheckedAt,
					},
				}
			}
		}
	}

	return urlMap
}

func (s *Scheduler) processTracked(ctx context.Context, t *tracked) {
	url := t.link.URL
	result, err := s.checker.CheckForUpdates(ctx, url, t.link.LastCheckedAt)
	if err != nil {
		s.log.Error("scheduler: check failed",
			slog.String("url", url.String()),
			slog.Any("error", err),
		)
		return
	}

	if !result.Updated {
		return
	}

	chatIDsToNotify := s.filterChatsToNotify(t, result.UpdatedAt)
	if len(chatIDsToNotify) == 0 {
		return
	}

	update := domain.LinkUpdate{
		ID:          t.link.ID,
		URL:         url,
		Description: result.Description,
		TgChatIDs:   chatIDsToNotify,
	}

	if err := s.client.SendUpdate(ctx, update); err != nil {
		s.log.Error("scheduler: send update failed",
			slog.String("url", url.String()),
			slog.Any("error", err),
		)
		return
	}

	s.updateLastChecked(ctx, t, chatIDsToNotify)
}

func (s *Scheduler) filterChatsToNotify(t *tracked, updatedAt time.Time) []int64 {
	chatIDs := make([]int64, 0, len(t.chatIDs))
	for _, chatID := range t.chatIDs {
		if updatedAt.After(t.lastCheckedAt[chatID]) {
			chatIDs = append(chatIDs, chatID)
		}
	}
	return chatIDs
}

func (s *Scheduler) updateLastChecked(ctx context.Context, t *tracked, chatIDs []int64) {
	now := time.Now()
	url := t.link.URL
	for _, chatID := range chatIDs {
		if err := s.storage.UpdateLinkLastChecked(ctx, chatID, url, now); err != nil {
			s.log.Error("scheduler: update last checked failed",
				slog.String("url", url.String()),
				slog.Int64("chatID", chatID),
				slog.Any("error", err),
			)
		}
	}
}
