package client

import (
	"context"
	"fmt"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type FallbackClient struct {
	primary  service.Client
	fallback service.Client
	log      *slog.Logger
}

var _ service.Client = (*FallbackClient)(nil)

func NewFallbackClient(primary, fallback service.Client, log *slog.Logger) *FallbackClient {
	return &FallbackClient{
		primary:  primary,
		fallback: fallback,
		log:      log,
	}
}

func (c *FallbackClient) SendUpdate(ctx context.Context, update domain.RawLinkUpdate) error {
	err := c.primary.SendUpdate(ctx, update)
	if err == nil {
		c.log.InfoContext(ctx, "update sent to primary transport successfully",
			slog.Int64("linkID", update.ID),
		)
		return nil
	}

	c.log.WarnContext(ctx, "primary transport failed, switching to fallback",
		slog.Int64("linkID", update.ID),
		slog.String("error", err.Error()),
	)

	fallbackErr := c.fallback.SendUpdate(ctx, update)
	if fallbackErr != nil {
		c.log.ErrorContext(ctx, "both primary and fallback transports failed",
			slog.Int64("linkID", update.ID),
			slog.String("primaryError", err.Error()),
			slog.String("fallbackError", fallbackErr.Error()),
		)
		return fmt.Errorf("both primary and fallback transports failed: primary[%w], fallback[%w]", err, fallbackErr)
	}
	c.log.InfoContext(ctx, "update sent to fallback transport successfully",
		slog.Int64("linkID", update.ID),
	)

	return nil
}
