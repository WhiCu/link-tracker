package service

import (
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type Prioritizer struct {
	cfg config.PrioritizationConfig
}

func NewPrioritizer(cfg config.PrioritizationConfig) Prioritizer {
	return Prioritizer{cfg: cfg}
}

func (p Prioritizer) Priority(text string) domain.Priority {
	textLower := strings.ToLower(text)

	for _, word := range p.cfg.HighKeywords {
		if strings.Contains(textLower, strings.ToLower(word)) {
			return domain.HighPriority
		}
	}

	for _, word := range p.cfg.LowKeywords {
		if strings.Contains(textLower, strings.ToLower(word)) {
			return domain.LowPriority
		}
	}

	return domain.MediumPriority
}
