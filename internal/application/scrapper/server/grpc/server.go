package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	connect "connectrpc.com/connect"
	"connectrpc.com/validate"
	scrapperservice "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/scrapper/v1/service/v1serviceconnect"
	srverror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/error"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/metrics"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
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
	v1serviceconnect.UnimplementedScrapperServiceHandler

	service Service
	log     *slog.Logger
}

func (s *Server) RegisterChat(ctx context.Context, req *connect.Request[scrapperservice.RegisterChatRequest]) (*connect.Response[scrapperservice.RegisterChatResponse], error) {
	chatID := req.Msg.GetId()
	s.log.DebugContext(ctx, "registering chat", slog.Int64("chatID", chatID))

	if err := s.service.RegisterChat(ctx, chatID); err != nil {
		return nil, domainErrorToConnect(err)
	}

	return connect.NewResponse(&scrapperservice.RegisterChatResponse{}), nil
}

func (s *Server) DeleteChat(ctx context.Context, req *connect.Request[scrapperservice.DeleteChatRequest]) (*connect.Response[scrapperservice.DeleteChatResponse], error) {
	chatID := req.Msg.GetId()
	s.log.DebugContext(ctx, "deleting chat", slog.Int64("chatID", chatID))

	if err := s.service.DeleteChat(ctx, chatID); err != nil {
		return nil, domainErrorToConnect(err)
	}

	return connect.NewResponse(&scrapperservice.DeleteChatResponse{}), nil
}

func (s *Server) GetLinks(ctx context.Context, req *connect.Request[scrapperservice.GetLinksRequest]) (*connect.Response[scrapperservice.GetLinksResponse], error) {
	chatID := req.Msg.GetTgChatId()
	s.log.DebugContext(ctx, "getting links", slog.Int64("chatID", chatID))

	links, err := s.service.GetLinks(ctx, chatID)
	if err != nil {
		return nil, domainErrorToConnect(err)
	}

	resp := &scrapperservice.GetLinksResponse{
		Links: domainLinksToProto(links),
		Size:  int32(len(links)),
	}

	return connect.NewResponse(resp), nil
}

func (s *Server) AddLink(ctx context.Context, req *connect.Request[scrapperservice.AddLinkRequest]) (*connect.Response[scrapperservice.AddLinkResponse], error) {
	chatID := req.Msg.GetTgChatId()
	linkReq := req.Msg.GetLink()

	s.log.DebugContext(ctx, "adding link",
		slog.Int64("chatID", chatID),
		slog.String("link", linkReq.GetLink()),
	)

	linkURL, connectErr := parseURL(linkReq.GetLink())
	if connectErr != nil {
		return nil, connectErr
	}

	link, err := s.service.AddLink(ctx, chatID, *linkURL, linkReq.GetTags(), linkReq.GetFilters())
	if err != nil {
		return nil, domainErrorToConnect(err)
	}

	return connect.NewResponse(&scrapperservice.AddLinkResponse{
		Link: domainLinkToProto(*link),
	}), nil
}

func (s *Server) RemoveLink(ctx context.Context, req *connect.Request[scrapperservice.RemoveLinkRequest]) (*connect.Response[scrapperservice.RemoveLinkResponse], error) {
	chatID := req.Msg.GetTgChatId()
	linkReq := req.Msg.GetLink()

	s.log.DebugContext(ctx, "removing link",
		slog.Int64("chatID", chatID),
		slog.String("link", linkReq.GetLink()),
	)

	linkURL, connectErr := parseURL(linkReq.GetLink())
	if connectErr != nil {
		return nil, connectErr
	}

	link, err := s.service.RemoveLink(ctx, chatID, *linkURL)
	if err != nil {
		return nil, domainErrorToConnect(err)
	}

	return connect.NewResponse(&scrapperservice.RemoveLinkResponse{
		Link: domainLinkToProto(*link),
	}), nil
}

func (s *Server) AddLinkTag(ctx context.Context, req *connect.Request[scrapperservice.AddLinkTagRequest]) (*connect.Response[scrapperservice.AddLinkTagResponse], error) {
	tagReq := req.Msg.GetRequest()
	if tagReq == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("request is required"))
	}

	if err := s.handleTagOperation(
		ctx,
		req.Msg.GetTgChatId(),
		tagReq.GetLink(),
		tagReq.GetTag(),
		"adding tag to link",
		s.service.AddLinkTag,
	); err != nil {
		return nil, domainErrorToConnect(err)
	}

	return connect.NewResponse(&scrapperservice.AddLinkTagResponse{}), nil
}

func (s *Server) RemoveLinkTag(ctx context.Context, req *connect.Request[scrapperservice.RemoveLinkTagRequest]) (*connect.Response[scrapperservice.RemoveLinkTagResponse], error) {
	tagReq := req.Msg.GetRequest()
	if tagReq == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("request is required"))
	}

	if err := s.handleTagOperation(
		ctx,
		req.Msg.GetTgChatId(),
		tagReq.GetLink(),
		tagReq.GetTag(),
		"removing tag from link",
		s.service.RemoveLinkTag,
	); err != nil {
		return nil, domainErrorToConnect(err)
	}

	return connect.NewResponse(&scrapperservice.RemoveLinkTagResponse{}), nil
}

func (s *Server) handleTagOperation(
	ctx context.Context,
	chatID int64,
	rawLink string,
	tag string,
	logMessage string,
	action func(context.Context, int64, url.URL, string) error,
) error {
	s.log.DebugContext(ctx, logMessage,
		slog.Int64("chatID", chatID),
		slog.String("link", rawLink),
		slog.String("tag", tag),
	)

	linkURL, connectErr := parseURL(rawLink)
	if connectErr != nil {
		return connectErr
	}

	return action(ctx, chatID, *linkURL, tag)
}

func parseURL(raw string) (*url.URL, *connect.Error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	return u, nil
}

func domainErrorToConnect(err error) *connect.Error {
	switch {
	case errors.Is(err, srverror.ErrChatAlreadyExists),
		errors.Is(err, srverror.ErrLinkAlreadyExists),
		errors.Is(err, srverror.ErrTagAlreadyExists):
		return connect.NewError(connect.CodeAlreadyExists, err)
	case errors.Is(err, srverror.ErrChatNotFound),
		errors.Is(err, srverror.ErrLinkNotFound),
		errors.Is(err, srverror.ErrTagNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, srverror.ErrHostNotSupported):
		return connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return connect.NewError(connect.CodeInternal, err)
	}
}

func newMetricsInterceptor(metrics *metrics.ScrapperMetrics) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if metrics == nil {
				return next(ctx, req)
			}

			resp, err := next(ctx, req)
			code := connect.CodeOf(err)

			source := req.Header().Get("X-Source")
			if source == "" {
				source = "bot"
			}

			metrics.APIRequests.Add(ctx, 1, metric.WithAttributes(
				attribute.String("method", req.Spec().Procedure),
				attribute.String("protocol", req.Peer().Protocol),
				attribute.String("status_code", code.String()),
				attribute.String("source", source),
			))

			return resp, err
		}
	}
}

func New(cfg config.ServerConfig, log *slog.Logger, service Service, metrics *metrics.ScrapperMetrics) (*http.Server, error) {
	srv := &Server{log: log, service: service}

	validateInterceptor := validate.NewInterceptor(
		validate.WithoutErrorDetails(),
	)

	path, handler := v1serviceconnect.NewScrapperServiceHandler(
		srv,
		connect.WithInterceptors(
			newMetricsInterceptor(metrics),
			validateInterceptor,
		),
	)
	mux := http.NewServeMux()
	mux.Handle(path, handler)

	log.Debug("grpc server started", slog.String("host", cfg.Host), slog.String("port", cfg.Port))

	s := &http.Server{
		Addr:    cfg.Host + ":" + cfg.Port,
		Handler: mux,
	}

	s.Protocols = new(http.Protocols)
	s.Protocols.SetHTTP1(true)
	s.Protocols.SetUnencryptedHTTP2(true)

	return s, nil

}
