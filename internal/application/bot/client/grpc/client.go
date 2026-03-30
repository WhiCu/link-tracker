package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"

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
	links, err := c.GetLinks(ctx, chatID)
	if err != nil {
		return err
	}

	target, ok := findLinkByURL(links, linkURL)
	if !ok {
		return clienterror.ErrLinkNotFound
	}

	if slices.Contains(target.Tags, tag) {
		return clienterror.ErrTagAlreadyExists
	}

	newTags := append(append([]string(nil), target.Tags...), tag)
	if _, err = c.DeleteLink(ctx, chatID, linkURL); err != nil {
		return err
	}

	_, err = c.AddLink(ctx, chatID, linkURL, newTags)
	return err
}

func (c *Client) RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error {
	links, err := c.GetLinks(ctx, chatID)
	if err != nil {
		return err
	}

	target, ok := findLinkByURL(links, linkURL)
	if !ok {
		return clienterror.ErrLinkNotFound
	}

	idx := slices.Index(target.Tags, tag)
	if idx < 0 {
		return clienterror.ErrTagNotFound
	}

	newTags := make([]string, 0, len(target.Tags)-1)
	newTags = append(newTags, target.Tags[:idx]...)
	newTags = append(newTags, target.Tags[idx+1:]...)

	if _, err = c.DeleteLink(ctx, chatID, linkURL); err != nil {
		return err
	}

	_, err = c.AddLink(ctx, chatID, linkURL, newTags)
	return err
}

func findLinkByURL(links []domain.Link, linkURL url.URL) (domain.Link, bool) {
	for _, link := range links {
		if link.URL.String() == linkURL.String() {
			return link, true
		}
	}

	return domain.Link{}, false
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
		if operation == "register chat" {
			return clienterror.ErrChatAlreadyRegistered
		}
		return clienterror.ErrLinkAlreadyTracked
	case connect.CodeNotFound:
		switch operation {
		case "get links", "register chat", "delete chat", "add link":
			return clienterror.ErrChatNotFound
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
