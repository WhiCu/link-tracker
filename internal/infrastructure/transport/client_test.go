package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
)

func TestResilientTransport(t *testing.T) {
	Convey("Given a Resilient Transport", t, func() {
		cfg := config.ClientConfig{
			Resistant: config.ClientResistantConfig{
				Retry: config.RetryConfig{
					Attempts:        3,
					Delay:           1 * time.Millisecond,
					RetryableStatus: []int{500, 504},
				},
				CircuitBreaker: config.CircuitBreakerConfig{
					MinRequests:          5,
					FailureRateThreshold: 0.5,
					MaxRequests:          1,
					Timeout:              1 * time.Second,
				},
			},
		}

		Convey("Context Timeout - Should respect request deadline (TC-1.1)", func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				time.Sleep(50 * time.Millisecond)
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			transport := newResilientTransport(cfg, nil)
			client := &http.Client{Transport: transport}

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
			defer cancel()

			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
			start := time.Now()
			_, err := client.Do(req)
			duration := time.Since(start)

			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "context deadline exceeded")
			So(duration, ShouldBeLessThan, 40*time.Millisecond)
		})

		Convey("Retry Logic - Success after failures (TC-2.1)", func() {
			var attempts int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				curr := atomic.AddInt32(&attempts, 1)
				if curr < 3 {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			transport := newResilientTransport(cfg, nil)
			client := &http.Client{Transport: transport}

			req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
			resp, err := client.Do(req)

			So(err, ShouldBeNil)
			So(resp, ShouldNotBeNil)
			So(resp.StatusCode, ShouldEqual, http.StatusOK)
			So(atomic.LoadInt32(&attempts), ShouldEqual, 3)
		})

		Convey("Retry Logic - No retry on 4xx (TC-2.2)", func() {
			var attempts int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&attempts, 1)
				w.WriteHeader(http.StatusBadRequest)
			}))
			defer server.Close()

			transport := newResilientTransport(cfg, nil)
			client := &http.Client{Transport: transport}

			req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
			resp, err := client.Do(req)

			So(err, ShouldBeNil)
			So(resp, ShouldNotBeNil)
			So(resp.StatusCode, ShouldEqual, http.StatusBadRequest)
			So(atomic.LoadInt32(&attempts), ShouldEqual, 1)
		})

		Convey("Retry Interval - should respect constant backoff delay (TC-2.3)", func() {
			var timestamps []time.Time
			var mu sync.Mutex

			delay := 50 * time.Millisecond
			cfg.Resistant.Retry.Delay = delay
			cfg.Resistant.Retry.Attempts = 3

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				timestamps = append(timestamps, time.Now())
				mu.Unlock()
				w.WriteHeader(http.StatusInternalServerError)
			}))
			defer server.Close()

			transport := newResilientTransport(cfg, nil)
			client := &http.Client{Transport: transport}

			req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
			_, _ = client.Do(req)

			So(len(timestamps), ShouldEqual, 3)

			for i := 1; i < len(timestamps); i++ {
				actualDelay := timestamps[i].Sub(timestamps[i-1])
				So(actualDelay, ShouldBeGreaterThanOrEqualTo, delay-(5*time.Millisecond))
			}
		})

		Convey("Circuit Breaker - transition to OPEN state (TC-4.1)", func() {
			cfg.Resistant.CircuitBreaker.MinRequests = 1
			cfg.Resistant.CircuitBreaker.FailureRateThreshold = 0.5
			cfg.Resistant.Retry.Attempts = 1

			var attempts int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&attempts, 1)
				w.WriteHeader(http.StatusInternalServerError)
			}))
			defer server.Close()

			transport := newResilientTransport(cfg, nil)
			timeout := 10 * time.Millisecond
			client := &http.Client{Transport: transport, Timeout: timeout}
			req, _ := http.NewRequest(http.MethodGet, server.URL, nil)

			resp, err := client.Do(req)
			So(err, ShouldBeNil)
			So(resp, ShouldNotBeNil)
			So(resp.StatusCode, ShouldEqual, http.StatusInternalServerError)

			serverAttemptsSoFar := atomic.LoadInt32(&attempts)
			start := time.Now()
			_, err = client.Do(req)
			duration := time.Since(start)

			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "circuit breaker is open")
			So(atomic.LoadInt32(&attempts), ShouldEqual, serverAttemptsSoFar)
			So(duration, ShouldBeLessThan, timeout)
		})

		Convey("Circuit Breaker - Recovery to CLOSED via HALF-OPEN (TC-4.2)", func() {
			cfg.Resistant.CircuitBreaker.MinRequests = 1
			cfg.Resistant.CircuitBreaker.MaxRequests = 1
			cfg.Resistant.CircuitBreaker.Timeout = 10 * time.Millisecond
			cfg.Resistant.Retry.Attempts = 1

			var attempts int32
			fail := true
			var mu sync.Mutex

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&attempts, 1)
				mu.Lock()
				if fail {
					w.WriteHeader(http.StatusInternalServerError)
				} else {
					w.WriteHeader(http.StatusOK)
				}
				mu.Unlock()
			}))
			defer server.Close()

			transport := newResilientTransport(cfg, nil)
			client := &http.Client{Transport: transport}
			req, _ := http.NewRequest(http.MethodGet, server.URL, nil)

			_, _ = client.Do(req)
			_, err := client.Do(req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "circuit breaker is open")

			time.Sleep(15 * time.Millisecond)

			mu.Lock()
			fail = false
			mu.Unlock()

			resp, err := client.Do(req)
			So(err, ShouldBeNil)
			So(resp, ShouldNotBeNil)
			So(resp.StatusCode, ShouldEqual, http.StatusOK)

			resp, err = client.Do(req)
			So(err, ShouldBeNil)
			So(resp, ShouldNotBeNil)
			So(resp.StatusCode, ShouldEqual, http.StatusOK)
		})

		Convey("Circuit Breaker - HALF-OPEN failure returns to OPEN (TC-4.3)", func() {
			cfg.Resistant.CircuitBreaker.MinRequests = 1
			cfg.Resistant.CircuitBreaker.MaxRequests = 1
			cfg.Resistant.CircuitBreaker.Timeout = 10 * time.Millisecond
			cfg.Resistant.Retry.Attempts = 1

			var attempts int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&attempts, 1)
				w.WriteHeader(http.StatusInternalServerError)
			}))
			defer server.Close()

			transport := newResilientTransport(cfg, nil)
			client := &http.Client{Transport: transport}
			req, _ := http.NewRequest(http.MethodGet, server.URL, nil)

			_, _ = client.Do(req)
			_, err := client.Do(req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "circuit breaker is open")

			time.Sleep(15 * time.Millisecond)

			prevAttempts := atomic.LoadInt32(&attempts)
			resp, err := client.Do(req)
			So(err, ShouldBeNil)
			So(resp, ShouldNotBeNil)
			So(resp.StatusCode, ShouldEqual, http.StatusInternalServerError)
			So(atomic.LoadInt32(&attempts), ShouldEqual, prevAttempts+1)

			prevAttempts = atomic.LoadInt32(&attempts)
			_, err = client.Do(req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "circuit breaker is open")
			So(atomic.LoadInt32(&attempts), ShouldEqual, prevAttempts)
		})

	})
}
