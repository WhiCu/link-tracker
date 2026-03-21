package service

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/client"

	. "github.com/smartystreets/goconvey/convey"
)

func newSchedulerWithMocks(t *testing.T) (*Scheduler, *mocks.SchedulerStorage, *mocks.Client, *mocks.LinkChecker) {
	t.Helper()
	store := mocks.NewSchedulerStorage(t)
	mockClient := mocks.NewClient(t)
	checker := mocks.NewLinkChecker(t)
	sched := &Scheduler{
		ctx:     context.Background(),
		storage: store,
		checker: checker,
		client:  mockClient,
		log:     logger.NewNOPSlog(),
		cfg:     config.SchedulerConfig{ClientTimeout: 10 * time.Second, PageSize: 100},
	}
	return sched, store, mockClient, checker
}

func TestSchedulerTask(t *testing.T) {
	Convey("Scheduler", t, func() {
		githubURL, _ := url.Parse("https://github.com/user/repo")
		sched, store, mockClient, checker := newSchedulerWithMocks(t)
		Convey("Планировщик отправляет обновление только подписанным пользователям", func() {

			// Только чат 1 подписан на ссылку, чат 2 нет
			chatLinks := map[int64][]domain.Link{
				1: {{URL: *githubURL, LastCheckedAt: time.Now().Add(-1 * time.Hour)}},
			}
			checkResult := &client.CheckResult{Updated: true, UpdatedAt: time.Now(), Description: "New commit"}

			store.EXPECT().GetLinksToCheck(mock.Anything, 100, mock.Anything).
				RunAndReturn(func(_ context.Context, _ int, fn func(map[int64][]domain.Link) error) error {
					return fn(chatLinks)
				})
			checker.EXPECT().CheckForUpdates(mock.Anything, *githubURL, mock.Anything).Return(checkResult, nil)
			store.EXPECT().UpdateLinkLastChecked(mock.Anything, *githubURL).Return(nil)

			var capturedUpdates []domain.LinkUpdate
			mockClient.EXPECT().SendUpdate(mock.Anything, mock.Anything).
				RunAndReturn(func(ctx context.Context, update domain.LinkUpdate) error {
					capturedUpdates = append(capturedUpdates, update)
					return nil
				})

			sched.task()

			So(capturedUpdates, ShouldHaveLength, 1)
			So(capturedUpdates[0].TgChatIDs, ShouldResemble, []int64{1})
			So(capturedUpdates[0].Description, ShouldEqual, "New commit")
		})

		Convey("Нет обновлений - клиент не вызывается", func() {

			chatLinks := map[int64][]domain.Link{
				1: {{URL: *githubURL, LastCheckedAt: time.Now().Add(-1 * time.Hour)}},
			}
			checkResult := &client.CheckResult{Updated: false}

			store.EXPECT().GetLinksToCheck(mock.Anything, 100, mock.Anything).
				RunAndReturn(func(_ context.Context, _ int, fn func(map[int64][]domain.Link) error) error {
					return fn(chatLinks)
				})
			checker.EXPECT().CheckForUpdates(mock.Anything, *githubURL, mock.Anything).Return(checkResult, nil)

			sched.task()

			store.AssertNotCalled(t, "UpdateLinkLastChecked")
			mockClient.AssertNotCalled(t, "SendUpdate")
		})

		Convey("Ошибка при проверке ссылки - не падает", func() {

			Convey("DeadlineExceeded", func() {

				chatLinks := map[int64][]domain.Link{
					1: {{URL: *githubURL, LastCheckedAt: time.Now().Add(-1 * time.Hour)}},
				}

				store.EXPECT().GetLinksToCheck(mock.Anything, 100, mock.Anything).
					RunAndReturn(func(_ context.Context, _ int, fn func(map[int64][]domain.Link) error) error {
						return fn(chatLinks)
					})
				checker.EXPECT().CheckForUpdates(mock.Anything, *githubURL, mock.Anything).
					Return(nil, context.DeadlineExceeded)

				sched.task()

				store.AssertNotCalled(t, "UpdateLinkLastChecked")
				mockClient.AssertNotCalled(t, "SendUpdate")
			})

			Convey("HTTP ошибка (403)", func() {
				chatLinks := map[int64][]domain.Link{
					1: {{URL: *githubURL, LastCheckedAt: time.Now().Add(-1 * time.Hour)}},
				}

				store.EXPECT().GetLinksToCheck(mock.Anything, 100, mock.Anything).
					RunAndReturn(func(_ context.Context, _ int, fn func(map[int64][]domain.Link) error) error {
						return fn(chatLinks)
					})
				checker.EXPECT().CheckForUpdates(mock.Anything, *githubURL, mock.Anything).
					Return(nil, errors.New("HTTP 403 Forbidden"))

				sched.task()

				store.AssertNotCalled(t, "UpdateLinkLastChecked")
				mockClient.AssertNotCalled(t, "SendUpdate")
			})
		})

		Convey("Обновление отправляется только чатам с lastChecked до обновления", func() {

			updateTime := time.Now()
			chatLinks := map[int64][]domain.Link{
				// Чат 1: lastChecked до обновления => должен получить уведомление
				1: {{URL: *githubURL, LastCheckedAt: updateTime.Add(-1 * time.Hour)}},
				// Чат 2: lastChecked после обновления => НЕ должен получить уведомление
				2: {{URL: *githubURL, LastCheckedAt: updateTime.Add(1 * time.Hour)}},
			}
			checkResult := &client.CheckResult{Updated: true, UpdatedAt: updateTime, Description: "Update"}

			store.EXPECT().GetLinksToCheck(mock.Anything, 100, mock.Anything).
				RunAndReturn(func(_ context.Context, _ int, fn func(map[int64][]domain.Link) error) error {
					return fn(chatLinks)
				})
			checker.EXPECT().CheckForUpdates(mock.Anything, *githubURL, mock.Anything).Return(checkResult, nil)
			store.EXPECT().UpdateLinkLastChecked(mock.Anything, *githubURL).Return(nil)

			var capturedUpdates []domain.LinkUpdate
			mockClient.EXPECT().SendUpdate(mock.Anything, mock.Anything).
				RunAndReturn(func(ctx context.Context, update domain.LinkUpdate) error {
					capturedUpdates = append(capturedUpdates, update)
					return nil
				})

			sched.task()

			So(capturedUpdates, ShouldHaveLength, 1)
			So(capturedUpdates[0].TgChatIDs, ShouldResemble, []int64{1})
		})
	})
}
