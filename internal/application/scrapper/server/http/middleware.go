package server

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/go-faster/jx"
	"github.com/ogen-go/ogen/middleware"
	api "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/api/scrapper/http"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"golang.org/x/time/rate"
)

// TODO: на данный момент реализован глобальный rate limiter
func NewRateLimitMiddleware(cfg config.RateLimitConfig) (api.Middleware, error) {

	cache, err := ristretto.NewCache(&ristretto.Config[string, *rate.Limiter]{
		NumCounters: cfg.NumCounters,
		MaxCost:     cfg.MaxCost,
		BufferItems: cfg.BufferItems,
	})
	if err != nil {
		return nil, fmt.Errorf("create cache: %w", err)
	}

	return func(req middleware.Request, next middleware.Next) (middleware.Response, error) {
		ip, err := IP(req.Raw)
		if err != nil {
			return middleware.Response{}, &InternalError{Err: err}
		}

		limiter, found := cache.Get(ip)
		if !found {
			limiter = rate.NewLimiter(rate.Limit(cfg.RPS), cfg.Burst)
			cache.SetWithTTL(ip, limiter, 1, cfg.TTL)
		}

		if !limiter.Allow() {
			return middleware.Response{}, &ErrTooManyRequests{}
		}

		return next(req)
	}, nil
}

func IP(r *http.Request) (string, error) {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	return ip, err
}

func HandleError(_ context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")

	var resp api.ApiErrorResponse
	switch err.(type) {
	case *ErrTooManyRequests:
		w.WriteHeader(http.StatusTooManyRequests)
		resp = TooManyRequestsResponse(err)
	case *InternalError:
		w.WriteHeader(http.StatusInternalServerError)
		resp = InternalServerErrorResponse(err)
	default:
		w.WriteHeader(http.StatusBadRequest)
		resp = BadRequestResponse(err)
	}

	enc := jx.GetEncoder()
	resp.Encode(enc)
	_, _ = w.Write(enc.Bytes())
}

func BadRequestResponse(err error) api.ApiErrorResponse {
	return api.ApiErrorResponse{
		Description:      api.NewOptString("Некорректные параметры запроса"),
		Code:             api.NewOptString("400"),
		ExceptionName:    api.NewOptString("ValidationError"),
		ExceptionMessage: api.NewOptString(err.Error()),
	}
}

func TooManyRequestsResponse(err error) api.ApiErrorResponse {
	return api.ApiErrorResponse{
		Description:      api.NewOptString("Слишком много запросов"),
		Code:             api.NewOptString("429"),
		ExceptionName:    api.NewOptString("TooManyRequestsError"),
		ExceptionMessage: api.NewOptString(err.Error()),
	}
}

func InternalServerErrorResponse(err error) api.ApiErrorResponse {
	return api.ApiErrorResponse{
		Description:      api.NewOptString("Внутренняя ошибка сервера"),
		Code:             api.NewOptString("500"),
		ExceptionName:    api.NewOptString("InternalServerError"),
		ExceptionMessage: api.NewOptString(err.Error()),
	}
}
