package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"

	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/scrapper/http"
	clienterror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Client struct {
	scrapper *api.Client
	log      *slog.Logger
}

func New(log *slog.Logger, client *http.Client, target string) (*Client, error) {
	scrapper, err := api.NewClient(target, api.WithClient(client))
	if err != nil {
		return nil, fmt.Errorf("create scrapper client: %w", err)
	}

	return &Client{
		scrapper: scrapper,
		log:      log,
	}, nil
}

func (c *Client) RegisterChat(ctx context.Context, chatID int64) error {
	res, err := c.scrapper.TgChatIDPost(ctx, api.TgChatIDPostParams{ID: chatID})
	if err != nil {
		c.log.Error("failed to register chat", slog.Any("error", err))
		var netErr net.Error
		if errors.As(err, &netErr) {
			return clienterror.ErrNetwork
		}
		return errors.New("failed to register chat")
	}

	switch res := res.(type) {
	case *api.TgChatIDPostOK:
		return nil
	case *api.TgChatIDPostConflict:
		return clienterror.ErrChatAlreadyRegistered
	case *api.TgChatIDPostBadRequest:
		return fmt.Errorf("bad request: %s", api.ApiErrorResponse(*res).Description.Or("unknown"))
	default:
		return fmt.Errorf("unexpected response: %T", res)
	}
}

func (c *Client) DeleteChat(ctx context.Context, chatID int64) error {
	res, err := c.scrapper.TgChatIDDelete(ctx, api.TgChatIDDeleteParams{ID: chatID})
	if err != nil {
		c.log.Error("failed to delete chat", slog.Any("error", err))
		var netErr net.Error
		if errors.As(err, &netErr) {
			return clienterror.ErrNetwork
		}
		return fmt.Errorf("delete chat: %w", err)
	}

	switch res := res.(type) {
	case *api.TgChatIDDeleteOK:
		return nil
	case *api.TgChatIDDeleteNotFound:
		return clienterror.ErrChatNotFound
	case *api.TgChatIDDeleteBadRequest:
		return fmt.Errorf("bad request: %s", api.ApiErrorResponse(*res).Description.Or("unknown"))
	default:
		return fmt.Errorf("unexpected response: %T", res)
	}
}

func (c *Client) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	res, err := c.scrapper.LinksGet(ctx, api.LinksGetParams{TgChatID: chatID})
	if err != nil {
		c.log.Error("failed to get links", slog.Any("error", err))
		var netErr net.Error
		if errors.As(err, &netErr) {
			return nil, clienterror.ErrNetwork
		}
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
		return nil, clienterror.ErrChatNotFound
	case *api.LinksGetBadRequest:
		return nil, fmt.Errorf("bad request: %s", api.ApiErrorResponse(*res).Description.Or("unknown"))
	default:
		return nil, fmt.Errorf("unexpected response: %T", res)
	}
}

func (c *Client) AddLink(ctx context.Context, chatID int64, link url.URL, tags []string) (*domain.Link, error) {
	req := &api.AddLinkRequest{
		Link: api.NewOptURI(link),
		Tags: tags,
	}
	res, err := c.scrapper.LinksPost(ctx, req, api.LinksPostParams{TgChatID: chatID})
	if err != nil {
		c.log.Error("failed to add link", slog.Any("error", err))
		var netErr net.Error
		if errors.As(err, &netErr) {
			return nil, clienterror.ErrNetwork
		}
		return nil, fmt.Errorf("add link: %w", err)
	}

	switch res := res.(type) {
	case *api.LinkResponse:
		l := apiLinkToDomain(*res)
		return &l, nil
	case *api.LinksPostConflict:
		return nil, clienterror.ErrLinkAlreadyTracked
	case *api.LinksPostNotFound:
		return nil, clienterror.ErrChatNotFound
	case *api.LinksPostBadRequest:
		return nil, fmt.Errorf("bad request: %s", api.ApiErrorResponse(*res).Description.Or("unknown"))
	default:
		return nil, fmt.Errorf("unexpected response: %T", res)
	}
}

func (c *Client) DeleteLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error) {
	req := &api.RemoveLinkRequest{
		Link: api.NewOptURI(link),
	}
	res, err := c.scrapper.LinksDelete(ctx, req, api.LinksDeleteParams{TgChatID: chatID})
	if err != nil {
		c.log.Error("failed to delete link", slog.Any("error", err))
		var netErr net.Error
		if errors.As(err, &netErr) {
			return nil, clienterror.ErrNetwork
		}
		return nil, fmt.Errorf("remove link: %w", err)
	}

	switch res := res.(type) {
	case *api.LinkResponse:
		l := apiLinkToDomain(*res)
		return &l, nil
	case *api.LinksDeleteNotFound:
		return nil, clienterror.ErrLinkNotFound
	case *api.LinksDeleteBadRequest:
		return nil, fmt.Errorf("bad request: %s", api.ApiErrorResponse(*res).Description.Or("unknown"))
	default:
		return nil, fmt.Errorf("unexpected response: %T", res)
	}
}

func (c *Client) AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	req := &api.AddLinkTagRequest{
		Link: linkURL,
		Tag:  tag,
	}
	res, err := c.scrapper.LinksTagsPost(ctx, req, api.LinksTagsPostParams{TgChatID: chatID})
	if err != nil {
		c.log.Error("failed to add link tag", slog.Any("error", err))
		var netErr net.Error
		if errors.As(err, &netErr) {
			return clienterror.ErrNetwork
		}
		return fmt.Errorf("add link tag: %w", err)
	}

	switch res := res.(type) {
	case *api.LinksTagsPostOK:
		return nil
	case *api.LinksTagsPostConflict:
		return clienterror.ErrTagAlreadyExists
	case *api.LinksTagsPostNotFound:
		return clienterror.ErrLinkNotFound
	case *api.LinksTagsPostBadRequest:
		return fmt.Errorf("bad request: %s", api.ApiErrorResponse(*res).Description.Or("unknown"))
	default:
		return fmt.Errorf("unexpected response: %T", res)
	}
}

func (c *Client) RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	req := &api.RemoveLinkTagRequest{
		Link: linkURL,
		Tag:  tag,
	}
	res, err := c.scrapper.LinksTagsDelete(ctx, req, api.LinksTagsDeleteParams{TgChatID: chatID})
	if err != nil {
		c.log.Error("failed to remove link tag", slog.Any("error", err))
		var netErr net.Error
		if errors.As(err, &netErr) {
			return clienterror.ErrNetwork
		}
		return fmt.Errorf("remove link tag: %w", err)
	}

	switch res := res.(type) {
	case *api.LinksTagsDeleteOK:
		return nil
	case *api.LinksTagsDeleteNotFound:
		return clienterror.ErrTagNotFound
	case *api.LinksTagsDeleteBadRequest:
		return fmt.Errorf("bad request: %s", api.ApiErrorResponse(*res).Description.Or("unknown"))
	default:
		return fmt.Errorf("unexpected response: %T", res)
	}
}

func apiLinkToDomain(l api.LinkResponse) domain.Link {
	return domain.Link{
		ID:      l.ID.Or(0),
		URL:     l.URL.Value,
		Tags:    l.Tags,
		Filters: l.Filters,
	}
}
