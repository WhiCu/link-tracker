package cache

import (
	"context"
	"errors"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

var ErrCacheMiss = errors.New("cache miss")

type NopLinksCache struct{}

func (NopLinksCache) GetLinks(_ context.Context, _ int64) ([]domain.Link, error) {
	return nil, ErrCacheMiss
}

func (NopLinksCache) SetLinks(_ context.Context, _ int64, _ []domain.Link) error {
	return nil
}

func (NopLinksCache) InvalidateLinks(_ context.Context, _ int64) error {
	return nil
}
