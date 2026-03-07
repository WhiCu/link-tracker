package client

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"

	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/scrapper/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Client struct {
	scrapper *api.Client
	log      *slog.Logger
}

func New(log *slog.Logger) (*Client, error) {
	scrapperURL := "http://localhost:8080" // TODO: взять из конфига
	scrapper, err := api.NewClient(scrapperURL)
	if err != nil {
		return nil, fmt.Errorf("create scrapper client: %w", err)
	}

	return &Client{
		scrapper: scrapper,
		log:      log,
	}, nil
}

// RegisterChat registers a chat in the scrapper service.
func (c *Client) RegisterChat(ctx context.Context, chatID int64) error {
	res, err := c.scrapper.TgChatIDPost(ctx, api.TgChatIDPostParams{ID: chatID})
	if err != nil {
		return fmt.Errorf("register chat: %w", err)
	}

	switch res.(type) {
	case *api.TgChatIDPostOK:
		return nil
	case *api.TgChatIDPostConflict:
		return nil // already registered, that's fine
	default:
		return fmt.Errorf("unexpected response: %T", res)
	}
}

// GetLinks returns all tracked links for a chat.
func (c *Client) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	res, err := c.scrapper.LinksGet(ctx, api.LinksGetParams{TgChatID: chatID})
	if err != nil {
		return nil, fmt.Errorf("get links: %w", err)
	}

	switch res := res.(type) {
	case *api.ListLinksResponse:
		links := make([]domain.Link, 0, len(res.Links))
		for _, l := range res.Links {
			links = append(links, apiLinkToDomain(l))
		}
		return links, nil
	case *api.LinksGetNotFound:
		return nil, fmt.Errorf("chat not found")
	default:
		return nil, fmt.Errorf("unexpected response: %T", res)
	}
}

// AddLink adds a link to tracking for a chat.
func (c *Client) AddLink(ctx context.Context, chatID int64, link url.URL, tags []string) (*domain.Link, error) {
	req := &api.AddLinkRequest{
		Link: api.NewOptURI(link),
		Tags: tags,
	}
	res, err := c.scrapper.LinksPost(ctx, req, api.LinksPostParams{TgChatID: chatID})
	if err != nil {
		return nil, fmt.Errorf("add link: %w", err)
	}

	switch res := res.(type) {
	case *api.LinkResponse:
		l := apiLinkToDomain(*res)
		return &l, nil
	case *api.LinksPostConflict:
		return nil, ErrLinkAlreadyTracked
	case *api.LinksPostNotFound:
		return nil, fmt.Errorf("chat not found")
	case *api.LinksPostBadRequest:
		return nil, fmt.Errorf("bad request: %s", api.ApiErrorResponse(*res).Description.Or("unknown"))
	default:
		return nil, fmt.Errorf("unexpected response: %T", res)
	}
}

// RemoveLink removes a link from tracking for a chat.
func (c *Client) RemoveLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error) {
	req := &api.RemoveLinkRequest{
		Link: api.NewOptURI(link),
	}
	res, err := c.scrapper.LinksDelete(ctx, req, api.LinksDeleteParams{TgChatID: chatID})
	if err != nil {
		return nil, fmt.Errorf("remove link: %w", err)
	}

	switch res := res.(type) {
	case *api.LinkResponse:
		l := apiLinkToDomain(*res)
		return &l, nil
	case *api.LinksDeleteNotFound:
		return nil, fmt.Errorf("link not found")
	case *api.LinksDeleteBadRequest:
		return nil, fmt.Errorf("bad request: %s", api.ApiErrorResponse(*res).Description.Or("unknown"))
	default:
		return nil, fmt.Errorf("unexpected response: %T", res)
	}
}

func apiLinkToDomain(l api.LinkResponse) domain.Link {
	return domain.Link{
		ID:   l.ID.Or(0),
		URL:  l.URL.Value,
		Tags: l.Tags,
	}
}
