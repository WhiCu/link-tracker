package server

import (
	"context"
	"errors"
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
		// case errors.Is(err, srverror.ErrInvalidChatID):
		// 	return toBadRequest[api.TgChatIDPostBadRequest](err), nil
		default:
			return nil, err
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
		// case errors.Is(err, srverror.ErrInvalidChatID):
		// 	return toBadRequest[api.TgChatIDDeleteBadRequest](err), nil
		default:
			return nil, err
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
		// case errors.Is(err, srverror.ErrInvalidChatID):
		// 	return toBadRequest[api.LinksGetBadRequest](err), nil
		default:
			return nil, err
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
		// case errors.Is(err, srverror.ErrInvalidChatID), errors.Is(err, srverror.ErrInvalidLink):
		// 	return toBadRequest[api.LinksPostBadRequest](err), nil
		default:
			return nil, err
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
		// case errors.Is(err, srverror.ErrInvalidChatID), errors.Is(err, srverror.ErrInvalidLink):
		// 	return toBadRequest[api.LinksDeleteBadRequest](err), nil
		default:
			return nil, err
		}
		// return toBadRequest[api.LinksDeleteBadRequest](err), nil
		// FIXME: если правильно понял ogen, то в случае ошибки сервера он должен вернуть 500, а не 400
		// поэтому я не стал использовать toBadRequest, который возвращает 400, а просто вернул ошибку, чтобы ogen сгенерировал 500
		// Вполне возможно что я сделал это не так как нужно
		// return nil, err
	}

	resp := domainLinkToAPI(*link)

	return &resp, nil
}

// New creates an [*http.Server]
func New(cfg config.ServerConfig, log *slog.Logger, service Service) (*http.Server, error) {
	srv := &Server{log: log, service: service}
	handler, err := api.NewServer(srv, api.WithErrorHandler(HandleError))
	if err != nil {
		return nil, err
	}

	return &http.Server{
		Addr:    cfg.Host + ":" + cfg.Port,
		Handler: handler,
	}, nil
}

func HandleError(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	resp := api.ApiErrorResponse{}
	resp.SetDescription(api.NewOptString("Некорректные параметры запроса"))
	resp.SetCode(api.NewOptString("400"))
	resp.SetExceptionName(api.NewOptString("ValidationError"))
	resp.SetExceptionMessage(api.NewOptString(err.Error()))

	enc := jx.GetEncoder()
	resp.Encode(enc)
	w.Write(enc.Bytes())
}
