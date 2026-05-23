package service

import (
	"context"
	"log/slog"
	"net/url"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/mock"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/agent/service/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

func mustURL(raw string) url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return *u
}

func TestGrouper_SingleUpdate(t *testing.T) {
	Convey("TC-2.2: Одиночное обновление без группировки", t, func() {
		ctx := context.Background()
		mc := mocks.NewClient(t)
		ms := mocks.NewSummarizer(t)
		prio := NewPrioritizer(config.PrioritizationConfig{
			HighKeywords: []string{"critical"},
			LowKeywords:  []string{"minor"},
		})

		g, err := NewGrouper(ctx, mc, ms, prio, slog.Default(), config.GroupingConfig{WindowMs: 30000})
		So(err, ShouldBeNil)

		update := domain.RawLinkUpdate{
			ID:          42,
			URL:         mustURL("https://github.com/org/repo"),
			Description: "regular update message",
			TgChatIDs:   []int64{100},
		}

		g.Add(update)

		ms.EXPECT().Summarize(mock.Anything, "regular update message").Return("regular update message")

		mc.EXPECT().SendUpdate(mock.Anything, mock.MatchedBy(func(u domain.ProcessedLinkUpdate) bool {
			return u.ID == 42 &&
				u.Priority == domain.MediumPriority &&
				u.Description == "regular update message" &&
				len(u.TgChatIDs) == 1 && u.TgChatIDs[0] == 100
		})).Return(nil)

		g.Flush(ctx)
	})
}

func TestGrouper_MultipleUpdates(t *testing.T) {
	Convey("TC-2.1: Группировка нескольких обновлений", t, func() {
		ctx := context.Background()
		mc := mocks.NewClient(t)
		ms := mocks.NewSummarizer(t)
		prio := NewPrioritizer(config.PrioritizationConfig{
			HighKeywords: []string{"critical"},
			LowKeywords:  []string{"minor"},
		})

		g, err := NewGrouper(ctx, mc, ms, prio, slog.Default(), config.GroupingConfig{WindowMs: 30000})
		So(err, ShouldBeNil)

		updates := []domain.RawLinkUpdate{
			{
				ID:          1,
				URL:         mustURL("https://github.com/org/repo"),
				Description: "critical security fix",
				TgChatIDs:   []int64{100},
			},
			{
				ID:          2,
				URL:         mustURL("https://github.com/org/repo"),
				Description: "minor typo fix",
				TgChatIDs:   []int64{100},
			},
		}

		g.Add(updates[0])
		g.Add(updates[1])

		groupedDesc := "1. critical security fix\n2. minor typo fix\n"
		summarizedDesc := "critical security and typo fixes"
		ms.EXPECT().Summarize(mock.Anything, groupedDesc).Return(summarizedDesc)

		mc.EXPECT().SendUpdate(mock.Anything, mock.MatchedBy(func(u domain.ProcessedLinkUpdate) bool {
			return u.Priority == domain.HighPriority &&
				u.Description == summarizedDesc &&
				len(u.TgChatIDs) == 1 && u.TgChatIDs[0] == 100
		})).Return(nil)

		g.Flush(ctx)
	})
}

func TestGrouper_DifferentChatIDs(t *testing.T) {
	Convey("Разные chatID не группируются вместе", t, func() {
		ctx := context.Background()
		mc := mocks.NewClient(t)
		ms := mocks.NewSummarizer(t)
		prio := NewPrioritizer(config.PrioritizationConfig{
			HighKeywords: []string{"critical"},
			LowKeywords:  []string{"minor"},
		})

		g, err := NewGrouper(ctx, mc, ms, prio, slog.Default(), config.GroupingConfig{WindowMs: 30000})
		So(err, ShouldBeNil)

		update1 := domain.RawLinkUpdate{
			ID:          1,
			URL:         mustURL("https://github.com/org/repo1"),
			Description: "update one",
			TgChatIDs:   []int64{100},
		}
		update2 := domain.RawLinkUpdate{
			ID:          2,
			URL:         mustURL("https://github.com/org/repo2"),
			Description: "update two",
			TgChatIDs:   []int64{200},
		}

		g.Add(update1)
		g.Add(update2)

		ms.EXPECT().Summarize(mock.Anything, "update one").Return("update one")
		ms.EXPECT().Summarize(mock.Anything, "update two").Return("update two")

		mc.EXPECT().SendUpdate(mock.Anything, mock.MatchedBy(func(u domain.ProcessedLinkUpdate) bool {
			return u.TgChatIDs[0] == 100 && u.Description == "update one"
		})).Return(nil)
		mc.EXPECT().SendUpdate(mock.Anything, mock.MatchedBy(func(u domain.ProcessedLinkUpdate) bool {
			return u.TgChatIDs[0] == 200 && u.Description == "update two"
		})).Return(nil)

		g.Flush(ctx)
	})
}

func TestGrouper_EmptyBuffer(t *testing.T) {
	Convey("Пустой буфер — Flush ничего не делает", t, func() {
		ctx := context.Background()
		mc := mocks.NewClient(t)
		ms := mocks.NewSummarizer(t)
		prio := NewPrioritizer(config.PrioritizationConfig{
			HighKeywords: []string{"critical"},
			LowKeywords:  []string{"minor"},
		})

		g, err := NewGrouper(ctx, mc, ms, prio, slog.Default(), config.GroupingConfig{WindowMs: 30000})
		So(err, ShouldBeNil)

		g.Flush(ctx)
	})
}
