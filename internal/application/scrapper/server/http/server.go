package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/go-faster/jx"
	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/scrapper/http"
	srverror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type Service interface {
	RegisterChat(ctx context.Context, chatID int64) error
	DeleteChat(ctx context.Context, chatID int64) error
	GetLinks(ctx context.Context, chatID int64) ([]domain.Link, error)
	AddLink(ctx context.Context, chatID int64, link url.URL, tags, filters []string) (*domain.Link, error)
	RemoveLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error)
	AddLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error
	RemoveLinkTag(ctx context.Context, chatID int64, linkURL url.URL, tag string) error
}

type Server struct {
	api.UnimplementedHandler

	service Service
	log     *slog.Logger
}

// TgChatIDPost implements [api.Handler].
func (s *Server) TgChatIDPost(ctx context.Context, params api.TgChatIDPostParams) (api.TgChatIDPostRes, error) {
	s.log.DebugContext(ctx, "registering chat", slog.Int64("chatID", params.ID))

	if err := s.service.RegisterChat(ctx, params.ID); err != nil {
		switch {
		case errors.Is(err, srverror.ErrChatAlreadyExists):
			return toConflict[api.TgChatIDPostConflict](err), nil
		default:
			return nil, fmt.Errorf("register chat: %w", err)
		}
	}

	return toOK[api.TgChatIDPostOK](), nil
}

// TgChatIDDelete implements [api.Handler].
func (s *Server) TgChatIDDelete(ctx context.Context, params api.TgChatIDDeleteParams) (api.TgChatIDDeleteRes, error) {
	s.log.DebugContext(ctx, "deleting chat", slog.Int64("chatID", params.ID))

	if err := s.service.DeleteChat(ctx, params.ID); err != nil {
		switch {
		case errors.Is(err, srverror.ErrChatNotFound):
			return toNotFound[api.TgChatIDDeleteNotFound](err), nil
		default:
			return nil, fmt.Errorf("delete chat: %w", err)
		}
	}

	return toOK[api.TgChatIDDeleteOK](), nil
}

// LinksGet implements [api.Handler].
func (s *Server) LinksGet(ctx context.Context, params api.LinksGetParams) (api.LinksGetRes, error) {
	s.log.DebugContext(ctx, "getting links", slog.Int64("chatID", params.TgChatID))

	links, err := s.service.GetLinks(ctx, params.TgChatID)
	if err != nil {
		switch {
		case errors.Is(err, srverror.ErrChatNotFound):
			return toNotFound[api.LinksGetNotFound](err), nil
		default:
			return nil, fmt.Errorf("get links: %w", err)
		}
	}

	resp := &api.ListLinksResponse{
		Links: make([]api.LinkResponse, 0, len(links)),
		Size:  api.NewOptInt32(int32(len(links))),
	}

	for _, l := range links {
		resp.Links = append(resp.Links, domainLinkToAPI(l))
	}

	return resp, nil
}

// LinksPost implements [api.Handler]
func (s *Server) LinksPost(ctx context.Context, req *api.AddLinkRequest, params api.LinksPostParams) (api.LinksPostRes, error) {
	s.log.DebugContext(ctx, "adding link",
		slog.Int64("chatID", params.TgChatID),
		slog.String("link", req.Link.Value.String()),
	)

	if !req.Link.IsSet() {
		return toBadRequest[api.LinksPostBadRequest](errors.New("link is required")), nil
	}

	link, err := s.service.AddLink(ctx, params.TgChatID, req.Link.Value, req.Tags, req.Filters)
	if err != nil {
		switch {
		case errors.Is(err, srverror.ErrChatNotFound):
			return toNotFound[api.LinksPostNotFound](err), nil
		case errors.Is(err, srverror.ErrLinkAlreadyExists):
			return toConflict[api.LinksPostConflict](err), nil
		case errors.Is(err, srverror.ErrHostNotSupported):
			return toBadRequest[api.LinksPostBadRequest](err), nil
		default:
			return nil, fmt.Errorf("add link: %w", err)
		}
	}

	resp := domainLinkToAPI(*link)

	return &resp, nil
}

// LinksDelete implements [api.Handler]
func (s *Server) LinksDelete(ctx context.Context, req *api.RemoveLinkRequest, params api.LinksDeleteParams) (api.LinksDeleteRes, error) {
	s.log.DebugContext(ctx, "deleting link",
		slog.Int64("chatID", params.TgChatID),
		slog.String("link", req.Link.Value.String()),
	)

	if !req.Link.IsSet() {
		return toBadRequest[api.LinksDeleteBadRequest](errors.New("link is required")), nil
	}

	link, err := s.service.RemoveLink(ctx, params.TgChatID, req.Link.Value)
	if err != nil {
		switch {
		case errors.Is(err, srverror.ErrChatNotFound), errors.Is(err, srverror.ErrLinkNotFound):
			return toNotFound[api.LinksDeleteNotFound](err), nil
		default:
			return nil, fmt.Errorf("remove link: %w", err)
		}
	}

	resp := domainLinkToAPI(*link)

	return &resp, nil
}

// LinksTagsPost implements [api.Handler]
func (s *Server) LinksTagsPost(ctx context.Context, req *api.AddLinkTagRequest, params api.LinksTagsPostParams) (api.LinksTagsPostRes, error) {
	s.log.DebugContext(ctx, "adding tag to link",
		slog.Int64("chatID", params.TgChatID),
		slog.String("link", req.Link.String()),
		slog.String("tag", req.Tag),
	)

	if err := s.service.AddLinkTag(ctx, params.TgChatID, req.Link, req.Tag); err != nil {
		s.log.DebugContext(ctx, "error adding a tag to a link",
			slog.Any("ERR", err),
			slog.Int64("chatID", params.TgChatID),
			slog.String("link", req.Link.String()),
			slog.String("tag", req.Tag),
		)
		switch {
		case errors.Is(err, srverror.ErrChatNotFound), errors.Is(err, srverror.ErrLinkNotFound):
			return toNotFound[api.LinksTagsPostNotFound](err), nil
		case errors.Is(err, srverror.ErrTagAlreadyExists):
			return toConflict[api.LinksTagsPostConflict](err), nil
		default:
			return nil, fmt.Errorf("add link tag: %w", err)
		}
	}

	return toOK[api.LinksTagsPostOK](), nil
}

// LinksTagsDelete implements [api.Handler]
func (s *Server) LinksTagsDelete(ctx context.Context, req *api.RemoveLinkTagRequest, params api.LinksTagsDeleteParams) (api.LinksTagsDeleteRes, error) {
	s.log.DebugContext(ctx, "removing tag from link",
		slog.Int64("chatID", params.TgChatID),
		slog.String("link", req.Link.String()),
		slog.String("tag", req.Tag),
	)

	if err := s.service.RemoveLinkTag(ctx, params.TgChatID, req.Link, req.Tag); err != nil {
		switch {
		case errors.Is(err, srverror.ErrChatNotFound), errors.Is(err, srverror.ErrLinkNotFound), errors.Is(err, srverror.ErrTagNotFound):
			return toNotFound[api.LinksTagsDeleteNotFound](err), nil
		default:
			return nil, fmt.Errorf("remove link tag: %w", err)
		}
	}

	return toOK[api.LinksTagsDeleteOK](), nil
}

// New creates an [*http.Server]
func New(cfg config.ServerConfig, log *slog.Logger, service Service) (*http.Server, error) {
	srv := &Server{log: log, service: service}
	handler, err := api.NewServer(srv, api.WithErrorHandler(HandleError))
	if err != nil {
		return nil, fmt.Errorf("create scrapper http server: %w", err)
	}

	return &http.Server{
		Addr:    cfg.Host + ":" + cfg.Port,
		Handler: handler,
	}, nil
}

func HandleError(_ context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	resp := api.ApiErrorResponse{}
	resp.SetDescription(api.NewOptString("Некорректные параметры запроса"))
	resp.SetCode(api.NewOptString("400"))
	resp.SetExceptionName(api.NewOptString("ValidationError"))
	resp.SetExceptionMessage(api.NewOptString(err.Error()))

	enc := jx.GetEncoder()
	resp.Encode(enc)
	_, _ = w.Write(enc.Bytes())
}
