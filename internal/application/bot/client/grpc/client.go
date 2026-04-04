package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	connect "connectrpc.com/connect"
	scrappermodels "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/models"
	scrapperservice "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/service/v1serviceconnect"
	clienterror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Client struct {
	client v1serviceconnect.ScrapperServiceClient
	log    *slog.Logger
}

func New(log *slog.Logger, client *http.Client, target string) (*Client, error) {
	scrapper := v1serviceconnect.NewScrapperServiceClient(
		client,
		target,
		connect.WithGRPC(),
	)

	return &Client{
		client: scrapper,
		log:    log,
	}, nil
}

func (c *Client) RegisterChat(ctx context.Context, chatID int64) error {
	_, err := c.client.RegisterChat(ctx, connect.NewRequest(&scrapperservice.RegisterChatRequest{
		Id: chatID,
	}))
	if err != nil {
		return connectErrorToDomain(err, "register chat")
	}
	return nil
}

func (c *Client) DeleteChat(ctx context.Context, chatID int64) error {
	_, err := c.client.DeleteChat(ctx, connect.NewRequest(&scrapperservice.DeleteChatRequest{
		Id: chatID,
	}))
	if err != nil {
		return connectErrorToDomain(err, "delete chat")
	}
	return nil
}

func (c *Client) GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error) {
	resp, err := c.client.GetLinks(ctx, connect.NewRequest(&scrapperservice.GetLinksRequest{
		TgChatId: chatID,
	}))
	if err != nil {
		return nil, connectErrorToDomain(err, "get links")
	}

	links := make([]domain.Link, 0, len(resp.Msg.GetLinks()))
	for _, l := range resp.Msg.GetLinks() {
		links = append(links, protoLinkToDomain(l))
	}
	return links, nil
}

func (c *Client) AddLink(ctx context.Context, chatID int64, link url.URL, tags []string) (*domain.Link, error) {
	resp, err := c.client.AddLink(ctx, connect.NewRequest(&scrapperservice.AddLinkRequest{
		TgChatId: chatID,
		Link: &scrappermodels.AddLinkRequest{
			Link: link.String(),
			Tags: tags,
		},
	}))
	if err != nil {
		return nil, connectErrorToDomain(err, "add link")
	}

	l := protoLinkToDomain(resp.Msg.GetLink())
	return &l, nil
}

func (c *Client) DeleteLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error) {
	resp, err := c.client.RemoveLink(ctx, connect.NewRequest(&scrapperservice.RemoveLinkRequest{
		TgChatId: chatID,
		Link: &scrappermodels.RemoveLinkRequest{
			Link: link.String(),
		},
	}))
	if err != nil {
		return nil, connectErrorToDomain(err, "remove link")
	}

	l := protoLinkToDomain(resp.Msg.GetLink())
	return &l, nil
}

func (c *Client) AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	_, err := c.client.AddLinkTag(ctx, connect.NewRequest(&scrapperservice.AddLinkTagRequest{
		TgChatId: chatID,
		Request: &scrappermodels.AddLinkTagRequest{
			Link: linkURL.String(),
			Tag:  tag,
		},
	}))
	if err != nil {
		return connectErrorToDomain(err, "add link tag")
	}

	return nil
}

func (c *Client) RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	_, err := c.client.RemoveLinkTag(ctx, connect.NewRequest(&scrapperservice.RemoveLinkTagRequest{
		TgChatId: chatID,
		Request: &scrappermodels.RemoveLinkTagRequest{
			Link: linkURL.String(),
			Tag:  tag,
		},
	}))
	if err != nil {
		return connectErrorToDomain(err, "remove link tag")
	}

	return nil
}

func protoLinkToDomain(l *scrappermodels.LinkResponse) domain.Link {
	u, _ := url.Parse(l.GetUrl())

	result := domain.Link{
		ID:      l.GetId(),
		Tags:    l.GetTags(),
		Filters: l.GetFilters(),
	}

	if u != nil {
		result.URL = *u
	}

	return result
}

func connectErrorToDomain(err error, operation string) error {
	var connectErr *connect.Error
	if !errors.As(err, &connectErr) {
		return fmt.Errorf("%s: %w", operation, err)
	}
	switch connectErr.Code() {
	case connect.CodeAlreadyExists:
		switch operation {
		case "register chat":
			return clienterror.ErrChatAlreadyRegistered
		case "add link tag":
			return clienterror.ErrTagAlreadyExists
		default:
			return clienterror.ErrLinkAlreadyTracked
		}
	case connect.CodeNotFound:
		switch operation {
		case "get links", "register chat", "delete chat", "add link":
			return clienterror.ErrChatNotFound
		case "remove link tag":
			return clienterror.ErrTagNotFound
		default:
			return clienterror.ErrLinkNotFound
		}
	case connect.CodeUnavailable:
		return clienterror.ErrNetwork
	case connect.CodeCanceled, connect.CodeUnknown,
		connect.CodeInvalidArgument, connect.CodeDeadlineExceeded,
		connect.CodePermissionDenied, connect.CodeResourceExhausted,
		connect.CodeFailedPrecondition, connect.CodeAborted,
		connect.CodeOutOfRange, connect.CodeUnimplemented,
		connect.CodeInternal, connect.CodeDataLoss,
		connect.CodeUnauthenticated:
		return fmt.Errorf("%s: %w", operation, err)
	}
	return fmt.Errorf("%s: %w", operation, err)
}
