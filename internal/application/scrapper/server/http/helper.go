package server

import (
	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/scrapper/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func domainLinkToAPI(l domain.Link) api.LinkResponse {
	return api.LinkResponse{
		ID:      api.NewOptInt64(l.ID),
		URL:     api.NewOptURI(l.URL),
		Tags:    l.Tags,
		Filters: l.Filters,
	}
}

func toOK[T any]() *T {
	var val T
	return &val
}

// FIXME: изначально хотел так встроить [api.ApiErrorResponse], но как-то не удалось это сделать, если знаете как, то подскажите
type apiError interface {
	~struct {
		Description      api.OptString `json:"description"`
		Code             api.OptString `json:"code"`
		ExceptionName    api.OptString `json:"exceptionName"`
		ExceptionMessage api.OptString `json:"exceptionMessage"`
		Stacktrace       []string      `json:"stacktrace"`
	}
}

func makeErrorResponse[T apiError](description, code string) *T {
	return &T{
		Description: api.NewOptString(description),
		Code:        api.NewOptString(code),
	}
}

func toBadRequest[T apiError](err error) *T {
	return makeErrorResponse[T](err.Error(), "400")
}

func toNotFound[T apiError](err error) *T {
	return makeErrorResponse[T](err.Error(), "404")
}

func toConflict[T apiError](err error) *T {
	return makeErrorResponse[T](err.Error(), "409")
}
