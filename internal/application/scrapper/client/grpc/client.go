package client

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	connect "connectrpc.com/connect"
	botmodels "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/models"
	botservice "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/service/v1serviceconnect"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Client struct {
	bot v1serviceconnect.BotServiceClient
	log *slog.Logger
}

var _ service.Client = (*Client)(nil)

func New(log *slog.Logger, client *http.Client, target string) (*Client, error) {
	bot := v1serviceconnect.NewBotServiceClient(
		client,
		target,
		connect.WithGRPC(),
	)

	return &Client{
		bot: bot,
		log: log,
	}, nil
}

func (c *Client) SendUpdate(ctx context.Context, update domain.RawLinkUpdate) error {
	c.log.DebugContext(ctx, "sending update to bot",
		slog.Int64("linkID", update.ID),
		slog.String("url", update.URL.String()),
		slog.Int("chats", len(update.TgChatIDs)),
	)

	req := connect.NewRequest(&botservice.SendUpdateRequest{
		Update: &botmodels.LinkUpdate{
			Id:          update.ID,
			Url:         update.URL.String(),
			Description: update.Description,
			TgChatIds:   update.TgChatIDs,
		},
	})

	_, err := c.bot.SendUpdate(ctx, req)
	if err != nil {
		return fmt.Errorf("send update to bot: %w", err)
	}

	c.log.InfoContext(ctx, "update sent to bot successfully",
		slog.Int64("linkID", update.ID),
	)

	return nil
}
