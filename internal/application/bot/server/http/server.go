package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-faster/jx"
	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/bot/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type Service interface {
	SendUpdate(ctx context.Context, update domain.ProcessedLinkUpdate) error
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

// New creates an [*http.Server].
func New(cfg config.ServerConfig, log *slog.Logger, service Service) (*http.Server, error) {
	srv := &Server{log: log, service: service}
	handler, err := api.NewServer(srv, api.WithErrorHandler(HandleError))
	if err != nil {
		return nil, fmt.Errorf("create bot http server: %w", err)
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
