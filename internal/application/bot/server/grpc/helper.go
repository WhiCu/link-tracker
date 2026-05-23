package server

import (
	"net/url"

	botmodels "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/models"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func protoLinkUpdateToDomain(update *botmodels.LinkUpdate) domain.ProcessedLinkUpdate {
	u, _ := url.Parse(update.GetUrl())

	result := domain.ProcessedLinkUpdate{
		ID:          update.GetId(),
		Priority:    domain.HighPriority,
		Description: update.GetDescription(),
		TgChatIDs:   update.GetTgChatIds(),
	}

	if u != nil {
		result.URL = *u
	}

	return result
}
