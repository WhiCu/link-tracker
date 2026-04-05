package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/samber/lo"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/markdown"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/workerpool"
)

func (s *Scheduler) task() {
	ctx, cancel := context.WithTimeout(s.ctx, s.cfg.ClientTimeout)
	defer cancel()

	s.log.Debug("workerConfig",
		slog.Int("pageSize", s.cfg.PageSize),
		slog.Int("workers", s.cfg.WorkerPool.Workers),
		slog.Int("workerBuf", s.cfg.WorkerPool.WorkerBuf),
	)
	s.log.Debug("scheduler: checking links for updates")

	wp := workerpool.New(
		s.cfg.WorkerPool.Workers,
		s.cfg.WorkerPool.WorkerBuf,
		s.processLinks(ctx),
		s.log.WithGroup("workerpool"),
	)

	err := s.storage.GetLinksToCheck(ctx, s.cfg.PageSize, func(chatLinks map[int64][]domain.Link) error {
		if !wp.Serve(chatLinks) {
			s.log.Warn("scheduler: worker pool is closed, skipping task")
		}
		return nil
	})
	if err != nil {
		s.log.Error("scheduler: failed to get tracked links", slog.Any("error", err))
		return
	}

	if err = wp.StopAndWaitContext(ctx); err != nil {
		s.log.Error("scheduler: failed to stop worker pool", slog.Any("error", err))
	}
	s.log.Debug("scheduler: check complete")
}

func (s *Scheduler) processLinks(ctx context.Context) func(map[int64][]domain.Link) error {
	return func(chatLinks map[int64][]domain.Link) error {
		failedByChat := make(map[int64][]failedLink)

		for _, t := range s.groupLinksByURL(chatLinks) {
			for _, chatID := range s.processTracked(ctx, t) {
				failedByChat[chatID] = append(failedByChat[chatID], failedLink{
					id:  t.link.ID,
					url: t.link.URL.String(),
				})
			}
		}

		s.sendFailedReports(ctx, failedByChat)
		return nil
	}
}

type failedLink struct {
	id  int64
	url string
}

func (s *Scheduler) sendFailedReports(ctx context.Context, failedByChat map[int64][]failedLink) {
	for chatID, links := range failedByChat {
		if len(links) == 0 {
			continue
		}

		uniqueLinks := lo.UniqBy(links, func(l failedLink) string { return l.url })

		reportID, ok := lo.Find(uniqueLinks, func(l failedLink) bool { return l.id > 0 })
		if !ok {
			s.log.Warn("scheduler: skip failed links report with non-positive id",
				slog.Int64("chat_id", chatID),
			)
			continue
		}

		reportURL, err := url.Parse(uniqueLinks[0].url)
		if err != nil {
			s.log.Error("scheduler: failed to parse report url",
				slog.Int64("chat_id", chatID),
				slog.String("url", uniqueLinks[0].url),
				slog.Any("error", err),
			)
			continue
		}

		report := domain.LinkUpdate{
			ID:          reportID.id,
			URL:         *reportURL,
			Description: buildFailedLinksReport(lo.Map(uniqueLinks, func(l failedLink, _ int) string { return l.url })),
			TgChatIDs:   []int64{chatID},
		}

		if sendErr := s.client.SendUpdate(ctx, report); sendErr != nil {
			s.log.Error("scheduler: failed to send error report",
				slog.Int64("chat_id", chatID),
				slog.Any("error", sendErr),
			)
		}
	}
}

func buildFailedLinksReport(links []string) string {
	sb := &strings.Builder{}
	fmt.Fprintln(sb, "Не удалось проверить обновления по следующим ссылкам:")
	for i, link := range links {
		fmt.Fprintf(sb, "%d\\. %s\n", i+1, markdown.MarkdownV2Replacer(link))
	}
	return sb.String()
}

type tracked struct {
	link          domain.Link
	chatIDs       []int64
	lastCheckedAt map[int64]time.Time
}

func (s *Scheduler) groupLinksByURL(chatLinks map[int64][]domain.Link) map[string]*tracked {
	urlMap := make(map[string]*tracked)

	for chatID, links := range chatLinks {
		for _, link := range links {
			key := link.URL.String()
			t, exists := urlMap[key]
			if !exists {
				urlMap[key] = &tracked{
					link:          link,
					chatIDs:       []int64{chatID},
					lastCheckedAt: map[int64]time.Time{chatID: link.LastCheckedAt},
				}
				continue
			}

			t.chatIDs = append(t.chatIDs, chatID)
			t.lastCheckedAt[chatID] = link.LastCheckedAt
			if link.LastCheckedAt.Before(t.link.LastCheckedAt) {
				t.link = link
			}
		}
	}

	return urlMap
}

func (s *Scheduler) processTracked(ctx context.Context, t *tracked) (failedChatIDs []int64) {
	result, err := s.checker.CheckForUpdates(ctx, t.link.URL, t.link.LastCheckedAt)
	if err != nil {
		s.log.Error("scheduler: update check failed",
			slog.String("url", t.link.URL.String()),
			slog.Any("error", err),
		)
		return t.chatIDs
	}

	if !result.Updated {
		return nil
	}

	chatIDsToNotify := s.filterChatsToNotify(t, result.UpdatedAt)
	if len(chatIDsToNotify) == 0 {
		return nil
	}

	for _, checkerUpdate := range result.Updates {
		if !s.sendUpdateToChats(ctx, t.link.ID, t.link.URL, checkerUpdate.Description, chatIDsToNotify) {
			return chatIDsToNotify
		}
	}

	s.updateLastChecked(ctx, t)
	return nil
}

func (s *Scheduler) sendUpdateToChats(ctx context.Context, id int64, updateURL url.URL, description string, chatIDs []int64) bool {
	update := domain.LinkUpdate{
		ID:          id,
		URL:         updateURL,
		Description: description,
		TgChatIDs:   chatIDs,
	}

	if err := s.client.SendUpdate(ctx, update); err != nil {
		s.log.Error("scheduler: failed to send update",
			slog.String("url", updateURL.String()),
			slog.Any("error", err),
		)
		return false
	}

	return true
}

func (s *Scheduler) filterChatsToNotify(t *tracked, updatedAt time.Time) []int64 {
	return lo.Filter(t.chatIDs, func(chatID int64, _ int) bool {
		return updatedAt.After(t.lastCheckedAt[chatID])
	})
}

func (s *Scheduler) updateLastChecked(ctx context.Context, t *tracked) {
	if err := s.storage.UpdateLinkLastChecked(ctx, t.link.URL); err != nil {
		s.log.Error("scheduler: failed to update last checked time",
			slog.String("url", t.link.URL.String()),
			slog.Any("error", err),
		)
	}
}
