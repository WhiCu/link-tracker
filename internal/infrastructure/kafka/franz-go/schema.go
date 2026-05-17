package franzgo

import (
	"github.com/hamba/avro/v2"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/domain"
)

type SchemaRegistration struct {
	Subject string
	Schema  avro.Schema
	Type    any
}

var (
	SchemaRawLinkUpdateEvent = SchemaRegistration{
		Subject: rawEventName,
		Schema:  (&domain.RawLinkUpdateEvent{}).Schema(),
		Type:    &domain.RawLinkUpdateEvent{},
	}
	SchemaProcessedLinkUpdateEvent = SchemaRegistration{
		Subject: processedEventName,
		Schema:  (&domain.ProcessedLinkUpdateEvent{}).Schema(),
		Type:    &domain.ProcessedLinkUpdateEvent{},
	}
)

const (
	rawEventName       = "gitlab.education.tbank.ru.linktracker.RawLinkUpdateEvent"
	processedEventName = "gitlab.education.tbank.ru.linktracker.ProcessedLinkUpdateEvent"
)
