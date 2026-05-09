package transport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	retry "github.com/avast/retry-go/v4"
	"github.com/samber/lo"
	"github.com/sony/gobreaker/v2"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type resilientTransport struct {
	cb          *gobreaker.CircuitBreaker[*http.Response]
	retryableFn func(statusCode int) bool
	retryCfg    config.RetryConfig
}

func newResilientTransport(cfg config.ClientConfig) http.RoundTripper {

	cb := gobreaker.NewCircuitBreaker[*http.Response](gobreaker.Settings{
		Name:         "bot-http",
		MaxRequests:  cfg.Resistant.CircuitBreaker.MaxRequests,
		Interval:     cfg.Resistant.CircuitBreaker.Interval,
		Timeout:      cfg.Resistant.CircuitBreaker.Timeout,
		BucketPeriod: cfg.Resistant.CircuitBreaker.BucketPeriod,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			if counts.Requests < cfg.Resistant.CircuitBreaker.MinRequests {
				return false
			}
			failureRate := float64(counts.TotalFailures) / float64(counts.Requests)
			return failureRate >= cfg.Resistant.CircuitBreaker.FailureRateThreshold
		},
		IsExcluded: func(err error) bool {
			return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
		},
	})

	return &resilientTransport{
		cb:          cb,
		retryableFn: retryableStatusCodes(cfg.Resistant.Retry.RetryableStatus),
		retryCfg:    cfg.Resistant.Retry,
	}
}

func (t *resilientTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil && req.Body != http.NoBody && req.GetBody == nil {
		return nil, fmt.Errorf("retry requires GetBody to be set on request")
	}

	var resp *http.Response

	retryErr := retry.Do(
		func() error {
			// Это создаёт новую копию тела практически в любом случае
			// https://cs.opensource.google/go/go/+/refs/tags/go1.26.3:src/net/http/request.go;l=923
			if req.GetBody != nil {
				body, err := req.GetBody()
				if err != nil {
					return retry.Unrecoverable(fmt.Errorf("get body: %w", err))
				}
				req.Body = body
			}

			if resp != nil {
				//TODO: надо найти заявление в документации,
				// что соединение не будет возвращено в пул,
				// если тело не прочитано до конца
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				resp = nil
			}

			var doErr error
			resp, doErr = t.cb.Execute(func() (*http.Response, error) {
				r, err := http.DefaultTransport.RoundTrip(req)
				if err != nil {
					return nil, err
				}
				if r.StatusCode >= http.StatusInternalServerError {
					return r, fmt.Errorf("server error: %d", r.StatusCode)
				}
				return r, nil
			})

			return doErr
		},
		retry.Attempts(t.retryCfg.Attempts),
		retry.Delay(t.retryCfg.Delay),
		retry.DelayType(retry.FixedDelay),
		retry.Context(req.Context()),
		retry.RetryIf(func(err error) bool {
			if errors.Is(err, gobreaker.ErrOpenState) || errors.Is(err, gobreaker.ErrTooManyRequests) {
				return false
			}
			if resp != nil {
				return t.retryableFn(resp.StatusCode)
			}
			return true
		}),
	)

	if resp != nil {
		return resp, nil
	}

	return nil, retryErr
}

func retryableStatusCodes(codes []int) func(statusCode int) bool {
	retryableSet := lo.SliceToMap(codes, func(code int) (int, struct{}) { return code, struct{}{} })
	return func(statusCode int) bool {
		_, ok := retryableSet[statusCode]
		return ok
	}
}
