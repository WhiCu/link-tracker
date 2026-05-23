package server

import (
	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/bot/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func apiLinkUpdateToDomain(req *api.LinkUpdate) domain.ProcessedLinkUpdate {
	return domain.ProcessedLinkUpdate{
		ID:          req.ID.Or(0),
		URL:         req.URL.Value,
		Priority:    domain.HighPriority,
		Description: req.Description.Or(""),
		TgChatIDs:   req.TgChatIds,
	}
}

func toBadRequest(err error) *api.ApiErrorResponse {
	return &api.ApiErrorResponse{
		Description: api.NewOptString(err.Error()),
		Code:        api.NewOptString("400"),
	}
}
