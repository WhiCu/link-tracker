package server

import (
	"context"
	"log/slog"
	"net/http"

	connect "connectrpc.com/connect"
	"connectrpc.com/validate"
	botservice "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/gen/go/bot/v1/service/v1serviceconnect"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type Service interface {
	SendUpdate(ctx context.Context, update domain.ProcessedLinkUpdate) error
}

type Server struct {
	v1serviceconnect.UnimplementedBotServiceHandler

	service Service
	log     *slog.Logger
}

func (s *Server) SendUpdate(ctx context.Context, req *connect.Request[botservice.SendUpdateRequest]) (*connect.Response[botservice.SendUpdateResponse], error) {
	update := req.Msg.GetUpdate()

	s.log.DebugContext(ctx, "received update",
		slog.Int64("id", update.GetId()),
		slog.String("url", update.GetUrl()),
		slog.Int("chats", len(update.GetTgChatIds())),
	)

	domainUpdate := protoLinkUpdateToDomain(update)

	if err := s.service.SendUpdate(ctx, domainUpdate); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	return connect.NewResponse(&botservice.SendUpdateResponse{}), nil
}

func New(cfg config.ServerConfig, log *slog.Logger, service Service) (*http.Server, error) {
	srv := &Server{log: log, service: service}

	validateInterceptor := validate.NewInterceptor(
		validate.WithoutErrorDetails(),
	)

	path, handler := v1serviceconnect.NewBotServiceHandler(
		srv,
		connect.WithInterceptors(validateInterceptor),
	)
	mux := http.NewServeMux()
	mux.Handle(path, handler)

	log.Debug("grpc server started", slog.String("host", cfg.Host), slog.String("port", cfg.Port))

	// https://www.clarityboss.com/blog/go-http2-cleartext-h2c-cloud-run
	s := &http.Server{
		Addr:    cfg.Host + ":" + cfg.Port,
		Handler: mux,
	}
	s.Protocols = new(http.Protocols)
	s.Protocols.SetHTTP1(true)
	s.Protocols.SetUnencryptedHTTP2(true)

	return s, nil
}
