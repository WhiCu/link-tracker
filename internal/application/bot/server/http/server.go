package server

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-faster/jx"
	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/bot/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type Service interface {
	SendUpdate(ctx context.Context, update domain.LinkUpdate) error
}

type Server struct {
	api.UnimplementedHandler

	service Service
	log     *slog.Logger
}

// UpdatesPost implements [api.Handler].
func (s *Server) UpdatesPost(ctx context.Context, req *api.LinkUpdate) (api.UpdatesPostRes, error) {
	s.log.DebugContext(ctx, "received update",
		slog.Int64("id", req.ID.Or(0)),
		slog.String("url", req.URL.Value.String()),
		slog.Int("chats", len(req.TgChatIds)),
	)

	update := apiLinkUpdateToDomain(req)

	if err := s.service.SendUpdate(ctx, update); err != nil {
		return toBadRequest(err), nil
	}

	return &api.UpdatesPostOK{}, nil
}

func New(cfg config.ServerConfig, log *slog.Logger, service Service) (*http.Server, error) {
	srv := &Server{log: log, service: service}
	handler, err := api.NewServer(srv, api.WithErrorHandler(HandleError))
	if err != nil {
		return nil, err
	}
	log.Debug("server started", slog.String("host", cfg.Host), slog.String("port", cfg.Port))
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
