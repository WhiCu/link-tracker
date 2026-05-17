package service

import (
	"context"
	"net/url"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/mock"
	"github.com/whicu-modules/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/agent/service/mocks"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func mustParseURL(raw string) url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return *u
}

func defaultSettings() Settings {
	return Settings{
		StopWords:       []string{"spam", "ads"},
		ExcludedAuthors: []string{"bot-user"},
		MinLength:       20,
		Threshold:       50,
	}
}

func validRawUpdate(author, desc string) domain.RawLinkUpdate {
	return domain.RawLinkUpdate{
		ID:          1,
		URL:         mustParseURL("https://github.com/org/repo"),
		Author:      author,
		Description: desc,
		TgChatIDs:   []int64{100},
	}
}

func newStrategyWithStub(client Client, settings Settings) *SimpleUpdateStrategy {
	summarizer := NewStubSummarizer(settings.Threshold)
	return NewStrategy(client, settings, summarizer, logger.NewNOPSlog())
}

func TestSimpleUpdateStrategy_Filtering(t *testing.T) {
	Convey("Filtering", t, func() {
		ctx := context.Background()

		Convey("TC-2.1: by stop-words (case insensitive)", func() {
			mockClient := mocks.NewClient(t)
			strategy := newStrategyWithStub(mockClient, defaultSettings())

			update := validRawUpdate("good-user", "This is a perfectly valid SpAm message here")

			mockClient.On("SendUpdate", mock.Anything, mock.Anything).Maybe().Return(nil)

			err := strategy.SendUpdate(ctx, update)

			So(err, ShouldBeNil)
			mockClient.AssertNotCalled(t, "SendUpdate", mock.Anything, mock.Anything)
		})

		Convey("TC-2.2: by excluded author", func() {
			mockClient := mocks.NewClient(t)
			strategy := newStrategyWithStub(mockClient, defaultSettings())

			update := validRawUpdate("bot-user", "This is a perfectly valid message here")

			mockClient.On("SendUpdate", mock.Anything, mock.Anything).Maybe().Return(nil)

			err := strategy.SendUpdate(ctx, update)

			So(err, ShouldBeNil)
			mockClient.AssertNotCalled(t, "SendUpdate", mock.Anything, mock.Anything)
		})

		Convey("TC-2.3: by min length", func() {
			mockClient := mocks.NewClient(t)
			strategy := newStrategyWithStub(mockClient, defaultSettings())

			update := validRawUpdate("good-user", "Short msg!")

			mockClient.On("SendUpdate", mock.Anything, mock.Anything).Maybe().Return(nil)

			err := strategy.SendUpdate(ctx, update)

			So(err, ShouldBeNil)
			mockClient.AssertNotCalled(t, "SendUpdate", mock.Anything, mock.Anything)
		})

		Convey("TC-2.4: valid update passes filters", func() {
			mockClient := mocks.NewClient(t)
			strategy := newStrategyWithStub(mockClient, defaultSettings())

			desc := "This is a perfectly valid message here"
			update := validRawUpdate("good-user", desc)

			mockClient.On("SendUpdate",
				mock.Anything,
				mock.MatchedBy(func(u domain.ProcessedLinkUpdate) bool {
					return u.ID == update.ID && u.Description == desc
				}),
			).Return(nil)

			err := strategy.SendUpdate(ctx, update)

			So(err, ShouldBeNil)
			mockClient.AssertExpectations(t)
		})
	})
}

func TestSimpleUpdateStrategy_Summarization(t *testing.T) {
	Convey("Summarization", t, func() {
		ctx := context.Background()

		Convey("TC-3.1: summarization of long text", func() {
			mockClient := mocks.NewClient(t)
			strategy := newStrategyWithStub(mockClient, defaultSettings())

			longDesc := strings.Repeat("a", 51)
			update := validRawUpdate("good-user", longDesc)

			expectedDesc := strings.Repeat("a", 50) + "..."

			mockClient.On("SendUpdate",
				mock.Anything,
				mock.MatchedBy(func(u domain.ProcessedLinkUpdate) bool {
					return u.Description == expectedDesc && u.ID == update.ID
				}),
			).Return(nil)

			err := strategy.SendUpdate(ctx, update)

			So(err, ShouldBeNil)
			mockClient.AssertExpectations(t)
		})

		Convey("TC-3.2: short text passes without changes", func() {
			mockClient := mocks.NewClient(t)
			strategy := newStrategyWithStub(mockClient, defaultSettings())

			shortDesc := strings.Repeat("b", 50)
			update := validRawUpdate("good-user", shortDesc)

			mockClient.On("SendUpdate",
				mock.Anything,
				mock.MatchedBy(func(u domain.ProcessedLinkUpdate) bool {
					return u.Description == shortDesc && u.ID == update.ID
				}),
			).Return(nil)

			err := strategy.SendUpdate(ctx, update)

			So(err, ShouldBeNil)
			mockClient.AssertExpectations(t)
		})
	})
}
