package server

import (
	scrappermodels "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/models"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func domainLinkToProto(l domain.Link) *scrappermodels.LinkResponse {
	return &scrappermodels.LinkResponse{
		Id:      l.ID,
		Url:     l.URL.String(),
		Tags:    l.Tags,
		Filters: l.Filters,
	}
}

func domainLinksToProto(links []domain.Link) []*scrappermodels.LinkResponse {
	result := make([]*scrappermodels.LinkResponse, 0, len(links))
	for _, l := range links {
		result = append(result, domainLinkToProto(l))
	}
	return result
}
