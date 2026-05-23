package transport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	retry "github.com/avast/retry-go/v4"
	"github.com/sony/gobreaker/v2"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

type resilientTransport struct {
	base        http.RoundTripper
	cb          *gobreaker.CircuitBreaker[*http.Response]
	retryableFn func(statusCode int) bool
	retryCfg    config.RetryConfig
	delayType   retry.DelayTypeFunc
}

func newResilientTransport(cfg config.ClientConfig) http.RoundTripper {
	base := http.DefaultTransport

	cb := gobreaker.NewCircuitBreaker[*http.Response](gobreaker.Settings{
		Name:         "bot-http",
		MaxRequests:  cfg.Resistant.CircuitBreaker.MaxRequests,
		Interval:     cfg.Resistant.CircuitBreaker.Interval,
		Timeout:      cfg.Resistant.CircuitBreaker.Timeout,
		BucketPeriod: cfg.Resistant.CircuitBreaker.BucketPeriod,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			if counts.Requests == 0 {
				return false
			}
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

	var delayType retry.DelayTypeFunc = retry.FixedDelay
	if cfg.Resistant.Retry.Strategy == "exponential" {
		delayType = retry.BackOffDelay
	}

	return &resilientTransport{
		base:        base,
		cb:          cb,
		retryableFn: retryableStatusCodes(cfg.Resistant.Retry.RetryableStatus),
		retryCfg:    cfg.Resistant.Retry,
		delayType:   delayType,
	}
}

func (t *resilientTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil && req.Body != http.NoBody && req.GetBody == nil {
		return nil, errors.New("retry requires GetBody to be set on request")
	}

	var resp *http.Response

	retryErr := retry.Do(
		func() error {
			// Это создаёт новую копию тела практически в любом случае
			// https://cs.opensource.google/go/go/+/refs/tags/go1.26.3:src/net/http/request.go;l=923
			if err := t.refreshRequestBody(req); err != nil {
				return retry.Unrecoverable(err)
			}

			drainAndClose(resp)

			var doErr error
			resp, doErr = t.cb.Execute(func() (*http.Response, error) {
				r, err := t.base.RoundTrip(req)
				if err != nil {
					return nil, fmt.Errorf("base round trip: %w", err)
				}
				if r.StatusCode >= http.StatusInternalServerError {
					return r, fmt.Errorf("server error: %d", r.StatusCode)
				}
				return r, nil
			})

			if doErr != nil {
				return fmt.Errorf("circuit breaker execute: %w", doErr)
			}
			return nil
		},
		retry.Attempts(t.retryCfg.Attempts),
		retry.Delay(t.retryCfg.Delay),
		retry.DelayType(t.delayType),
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

	return nil, fmt.Errorf("retry round trip: %w", retryErr)
}

func (t *resilientTransport) refreshRequestBody(req *http.Request) error {
	if req.GetBody == nil {
		return nil
	}

	body, err := req.GetBody()
	if err != nil {
		return fmt.Errorf("get body: %w", err)
	}

	if req.Body != nil {
		if err = req.Body.Close(); err != nil {
			return fmt.Errorf("close body: %w", err)
		}
	}

	req.Body = body
	return nil
}

func drainAndClose(r *http.Response) {
	if r == nil {
		return
	}
	// TODO: найти официальное подтверждение в документации,
	// что соединение не вернётся в пул без полного чтения тела.
	_, _ = io.Copy(io.Discard, r.Body)
	_ = r.Body.Close()
}

func retryableStatusCodes(codes []int) func(statusCode int) bool {
	retryableSet := make(map[int]struct{}, len(codes))
	for _, code := range codes {
		retryableSet[code] = struct{}{}
	}
	return func(statusCode int) bool {
		_, ok := retryableSet[statusCode]
		return ok
	}
}
