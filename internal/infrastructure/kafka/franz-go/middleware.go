package franzgo

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/twmb/franz-go/pkg/kgo"
)

type RetryConfig struct {
	MaxRetries      int
	Multiplier      float64
	MaxInterval     time.Duration
	InitialInterval time.Duration
}

type DeduplicationConfig struct {
	Enabled     bool
	Timeout     time.Duration
	CacheTTL    time.Duration
	NumCounters int64
	MaxCost     int64
	BufferItems int64
}

func Recoverer(log *slog.Logger) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, r *kgo.Record) (err error) {
			defer func() {
				if rec := recover(); rec != nil {
					log.Error("recovered from panic",
						slog.String("topic", r.Topic),
						slog.Int64("offset", r.Offset),
						slog.Any("panic", rec),
					)
					err = NewNonRetryableError(fmt.Errorf("panic: %v", rec))
				}
			}()
			return next(ctx, r)
		}
	}
}

func Retry(cfg RetryConfig) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, r *kgo.Record) error {
			var lastErr error
			wait := cfg.InitialInterval

			for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
				lastErr = next(ctx, r)
				if lastErr == nil {
					return nil
				}

				if IsNonRetryableError(lastErr) {
					return lastErr
				}

				if attempt < cfg.MaxRetries {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(wait):
					}

					wait = min(time.Duration(float64(wait)*cfg.Multiplier), cfg.MaxInterval)
				}
			}
			return lastErr
		}
	}
}

func DLQ(client *kgo.Client, dlqTopic string) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, r *kgo.Record) error {
			err := next(ctx, r)
			if err == nil {
				return nil
			}

			dlqRec := &kgo.Record{
				Topic: dlqTopic,
				Key:   r.Key,
				Value: r.Value,
				Headers: append(r.Headers[:len(r.Headers):len(r.Headers)],
					kgo.RecordHeader{
						Key:   "x-error-message",
						Value: []byte(err.Error()),
					},
					kgo.RecordHeader{
						Key:   "x-original-topic",
						Value: []byte(r.Topic),
					},
				),
			}

			if produceErr := client.ProduceSync(ctx, dlqRec).FirstErr(); produceErr != nil {
				return fmt.Errorf("original: %w; dlq produce: %w", err, produceErr)
			}

			return nil
		}
	}
}

type dedupCache struct {
	cache *ristretto.Cache[string, bool]
	ttl   time.Duration
}

func newDedupCache(cfg DeduplicationConfig) (*dedupCache, error) {
	c, err := ristretto.NewCache(&ristretto.Config[string, bool]{
		NumCounters: cfg.NumCounters,
		MaxCost:     cfg.MaxCost,
		BufferItems: cfg.BufferItems,
	})
	if err != nil {
		return nil, fmt.Errorf("create ristretto cache: %w", err)
	}
	return &dedupCache{cache: c, ttl: cfg.CacheTTL}, nil
}

func Deduplication(cfg DeduplicationConfig) (Middleware, error) {
	if !cfg.Enabled {
		return func(next Handler) Handler { return next }, nil
	}

	cache, err := newDedupCache(cfg)
	if err != nil {
		return nil, fmt.Errorf("create dedup cache: %w", err)
	}

	return func(next Handler) Handler {
		return func(ctx context.Context, r *kgo.Record) error {
			key := fmt.Sprintf("%s:%d:%d", r.Topic, r.Partition, r.Offset)
			for _, header := range r.Headers {
				if header.Key == "uuid" {
					key = string(header.Value)
					break
				}
			}

			if _, found := cache.cache.Get(key); found {
				return nil
			}

			if nextErr := next(ctx, r); nextErr != nil {
				return nextErr
			}

			cache.cache.SetWithTTL(key, true, 1, cache.ttl)
			return nil
		}
	}, nil
}
