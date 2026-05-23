package service

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

func testPrioConfig() config.PrioritizationConfig {
	return config.PrioritizationConfig{
		HighKeywords: []string{"critical", "urgent", "breaking", "security"},
		LowKeywords:  []string{"minor", "typo", "chore", "docs"},
	}
}

func TestPrioritizer(t *testing.T) {
	Convey("Приоритизация обновлений", t, func() {
		p := NewPrioritizer(testPrioConfig())

		Convey("TC-1.1: Обновление высокой значимости (high-keyword) → HIGH", func() {
			So(p.Priority("critical bug fix"), ShouldEqual, domain.HighPriority)
			So(p.Priority("urgent security patch"), ShouldEqual, domain.HighPriority)
			So(p.Priority("breaking change in API"), ShouldEqual, domain.HighPriority)
		})

		Convey("TC-1.2: Обновление обычной значимости (нет ключевых слов) → MEDIUM", func() {
			So(p.Priority("regular feature update"), ShouldEqual, domain.MediumPriority)
			So(p.Priority("added new endpoint"), ShouldEqual, domain.MediumPriority)
		})

		Convey("TC-1.3: Обновление низкой значимости (low-keyword) → LOW", func() {
			So(p.Priority("fix typo in readme"), ShouldEqual, domain.LowPriority)
			So(p.Priority("minor styling adjustment"), ShouldEqual, domain.LowPriority)
			So(p.Priority("chore: update dependencies"), ShouldEqual, domain.LowPriority)
		})

		Convey("High-ключевое слово имеет приоритет над low", func() {
			So(p.Priority("urgent fix for typo"), ShouldEqual, domain.HighPriority)
		})

		Convey("Сопоставление нечувствительно к регистру", func() {
			So(p.Priority("CRITICAL issue"), ShouldEqual, domain.HighPriority)
			So(p.Priority("Minor fix"), ShouldEqual, domain.LowPriority)
		})
	})
}
