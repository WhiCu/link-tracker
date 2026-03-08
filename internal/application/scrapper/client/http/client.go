package client

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/bot/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Client struct {
	bot *api.Client
	log *slog.Logger
}

var _ service.Client = (*Client)(nil)

func New(log *slog.Logger, client *http.Client, target string) (*Client, error) {
	bot, err := api.NewClient(target, api.WithClient(client))
	if err != nil {
		return nil, fmt.Errorf("create bot client: %w", err)
	}

	return &Client{
		bot: bot,
		log: log,
	}, nil
}

// SendUpdate implements [service.Client]
func (c *Client) SendUpdate(ctx context.Context, update domain.LinkUpdate) error {
	c.log.DebugContext(ctx, "sending update to bot",
		slog.Int64("linkID", update.ID),
		slog.String("url", update.URL.String()),
		slog.Int("chats", len(update.TgChatIDs)),
	)

	req := domainLinkUpdateToAPI(update)

	res, err := c.bot.UpdatesPost(ctx, &req)
	if err != nil {
		// TODO: создать ошибку в пакете scrapper/error
		return fmt.Errorf("send update to bot: %w", err)
	}

	switch res := res.(type) {
	case *api.UpdatesPostOK:
		c.log.InfoContext(ctx, "update sent to bot successfully",
			slog.Int64("linkID", update.ID),
		)
		return nil
	case *api.ApiErrorResponse:
		// TODO: создать ошибку в пакете scrapper/error
		return fmt.Errorf("bot returned error: %s", res.Description.Or("unknown error"))
	default:
		// TODO: создать ошибку в пакете scrapper/error
		return fmt.Errorf("unexpected response type: %T", res)
	}
}

func domainLinkUpdateToAPI(l domain.LinkUpdate) api.LinkUpdate {
	return api.LinkUpdate{
		ID:          api.NewOptInt64(l.ID),
		URL:         api.NewOptURI(l.URL),
		Description: api.NewOptString(l.Description),
		TgChatIds:   l.TgChatIDs,
	}
}
