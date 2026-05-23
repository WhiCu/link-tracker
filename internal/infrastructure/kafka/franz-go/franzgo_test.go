package franzgo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	mclient "github.com/moby/moby/client"
	. "github.com/smartystreets/goconvey/convey"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/redpanda"
	"github.com/twmb/franz-go/pkg/kgo"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	kafkadomain "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/domain"
)

const (
	kafkaBrokerReadyTimeout    = 5 * time.Minute
	kafkaWaitForMessageTimeout = 1 * time.Minute
)

func TestDockerAvailable(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("docker unavailable: %v", r)
		}
	}()

	ctx := t.Context()

	provider, err := testcontainers.NewDockerProvider()
	if err != nil {
		t.Skipf("docker provider: %v", err)
	}
	defer provider.Close()

	dockerClient := provider.Client()
	info, err := dockerClient.Info(ctx, mclient.InfoOptions{})
	if err != nil {
		t.Fatalf("docker info: %v", err)
	}
	host, err := provider.DaemonHost(ctx)
	if err != nil {
		t.Fatalf("daemon host: %v", err)
	}

	t.Logf("Docker host: %s", host)
	t.Logf("Docker version: %s", info.Info.ServerVersion)
	t.Logf("OS: %s / %s", info.Info.OSType, info.Info.Architecture)
}

type kafkaEnv struct {
	brokers           []string
	schemaRegistryURL string
	cleanup           func()
}

func waitForKafkaAdmin(t *testing.T, adminURL string, timeout time.Duration) bool {
	t.Helper()
	httpClient := &http.Client{Timeout: 2 * time.Second}
	healthURL := adminURL + "/v1/cluster/health_overview"
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := httpClient.Get(healthURL)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				t.Logf("redpanda admin ready: %s", adminURL)
				return true
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	return false
}

func waitForKafkaBroker(t *testing.T, broker string, timeout time.Duration) bool {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		cl, err := kgo.NewClient(
			kgo.SeedBrokers(broker),
			kgo.DialTimeout(2*time.Second),
			kgo.RequestTimeoutOverhead(2*time.Second),
		)
		if err == nil {
			if err := cl.Ping(context.Background()); err == nil {
				cl.Close()
				t.Logf("✅ kafka broker ready: %s", broker)
				return true
			}
			cl.Close()
		}
		t.Logf("kafka broker not ready yet (%s): %v", broker, err)
		time.Sleep(500 * time.Millisecond)
	}
	t.Logf("❌ kafka broker %s did not become ready", broker)
	return false
}

func setupRedpanda(t *testing.T) (kafkaEnv, bool) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Skipf("docker unavailable: %v", r)
		}
	}()

	ctx := t.Context()

	container, err := redpanda.Run(ctx,
		"redpandadata/redpanda:v26.1.6",
		redpanda.WithAutoCreateTopics(),
	)
	if err != nil {
		t.Skipf("cannot start redpanda: %v", err)
		return kafkaEnv{}, false
	}

	broker, err := container.KafkaSeedBroker(ctx)
	if err != nil {
		_ = container.Terminate(ctx)
		t.Fatalf("broker address: %v", err)
	}

	schemaRegistry, err := container.SchemaRegistryAddress(ctx)
	if err != nil {
		_ = container.Terminate(ctx)
		t.Fatalf("schema registry address: %v", err)
	}

	host, _, _ := net.SplitHostPort(broker)
	adminPort, err := container.MappedPort(ctx, "9644/tcp")
	if err != nil {
		_ = container.Terminate(ctx)
		t.Fatalf("admin port: %v", err)
	}
	adminURL := fmt.Sprintf("http://%s:%s", host, adminPort.Port())

	if !waitForKafkaAdmin(t, adminURL, 30*time.Second) {
		_ = container.Terminate(ctx)
		t.Skipf("redpanda admin did not become ready in time")
		return kafkaEnv{}, false
	}

	if !waitForKafkaBroker(t, broker, kafkaBrokerReadyTimeout) {
		_ = container.Terminate(ctx)
		t.Skipf("kafka broker %s did not become ready in time", broker)
		return kafkaEnv{}, false
	}

	t.Logf("✅ kafka ready: broker=%s schemaRegistry=%s", broker, schemaRegistry)

	return kafkaEnv{
		brokers:           []string{broker},
		schemaRegistryURL: schemaRegistry,
		cleanup: func() {
			_ = container.Terminate(context.Background())
		},
	}, true
}

func waitForMessages[T any](ch <-chan T, count int, timeout time.Duration) ([]T, bool) {
	var out []T
	deadline := time.After(timeout)
	for {
		select {
		case m := <-ch:
			out = append(out, m)
			if len(out) >= count {
				return out, true
			}
		case <-deadline:
			return out, false
		}
	}
}

func TestKafkaRoundTrip(t *testing.T) {
	env, ok := setupRedpanda(t)
	if !ok {
		return
	}
	defer env.cleanup()

	Convey("Kafka round-trip", t, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		topic := "test-round-trip"
		group := fmt.Sprintf("test-group-%d", time.Now().UnixMilli())

		cfg := config.KafkaConfig{
			SchemaRegistryURL: env.schemaRegistryURL,
		}

		codec, err := NewSerdeCodec(ctx, cfg.SchemaRegistryURL, SchemaRawLinkUpdateEvent)
		So(err, ShouldBeNil)

		pubClient, err := NewClient(env.brokers, kgo.AllowAutoTopicCreation())
		So(err, ShouldBeNil)
		defer pubClient.Close()

		publisher := NewPublisher(pubClient, codec)

		conClient, err := NewClient(env.brokers,
			kgo.ConsumerGroup(group),
			kgo.ConsumeTopics(topic),
			kgo.AllowAutoTopicCreation(),
		)
		So(err, ShouldBeNil)

		received := make(chan *kafkadomain.RawLinkUpdateEvent, 10)

		handler := func(ctx context.Context, record *kgo.Record) error {
			var event kafkadomain.RawLinkUpdateEvent
			if err := codec.Decode(record.Value, &event); err != nil {
				return err
			}
			received <- &event
			return nil
		}

		consumer := NewConsumer(conClient, slog.Default(), handler)

		consumerDone := make(chan struct{})
		go func() {
			defer close(consumerDone)
			_ = consumer.Run(ctx)
		}()
		defer func() {
			cancel()
			<-consumerDone
		}()

		Convey("published message is received by consumer", func() {
			event := &kafkadomain.RawLinkUpdateEvent{
				ID:          42,
				URL:         "https://github.com/org/repo",
				Description: "new commit",
				TgChatIds:   []int64{100, 200},
			}

			err = publisher.Publish(ctx, topic, nil, event)
			So(err, ShouldBeNil)

			msgs, wfmok := waitForMessages(received, 1, 60*time.Second)
			So(wfmok, ShouldBeTrue)
			So(msgs, ShouldHaveLength, 1)
			So(msgs[0].ID, ShouldEqual, 42)
			So(msgs[0].URL, ShouldEqual, "https://github.com/org/repo")
			So(msgs[0].TgChatIds, ShouldResemble, []int64{100, 200})
		})

		Convey("multiple messages are all received", func() {
			count := 5
			for i := range count {
				err = publisher.Publish(ctx, topic, nil, &kafkadomain.RawLinkUpdateEvent{
					ID:          int64(i),
					URL:         fmt.Sprintf("https://github.com/org/repo%d", i),
					Description: fmt.Sprintf("update %d", i),
					TgChatIds:   []int64{int64(i)},
				})
				So(err, ShouldBeNil)
			}

			msgs, wfmok := waitForMessages(received, count, 60*time.Second)
			So(wfmok, ShouldBeTrue)
			So(msgs, ShouldHaveLength, count)
		})
	})
}

func TestDeduplicationMiddleware(t *testing.T) {
	Convey("DeduplicationMiddleware", t, func() {
		cfg := DeduplicationConfig{
			Enabled:     true,
			CacheTTL:    1 * time.Minute,
			NumCounters: 1000,
			MaxCost:     1 << 20,
			BufferItems: 64,
		}

		dedup, err := Deduplication(cfg)
		So(err, ShouldBeNil)

		var callCount atomic.Int64

		handler := dedup(func(ctx context.Context, r *kgo.Record) error {
			callCount.Add(1)
			return nil
		})

		Convey("first message is processed", func() {
			r := &kgo.Record{
				Key:     []byte("key-1"),
				Value:   []byte("payload"),
				Headers: []kgo.RecordHeader{{Key: "uuid", Value: []byte(uuid.New().String())}},
			}
			err := handler(context.Background(), r)
			So(err, ShouldBeNil)
			So(callCount.Load(), ShouldEqual, 1)
		})

		Convey("duplicate message (same UUID) is dropped", func() {
			key := []byte("key-2")
			sameUUID := uuid.New().String()

			r1 := &kgo.Record{Key: key, Value: []byte("payload1"), Headers: []kgo.RecordHeader{{Key: "uuid", Value: []byte(sameUUID)}}}
			r2 := &kgo.Record{Key: key, Value: []byte("payload2"), Headers: []kgo.RecordHeader{{Key: "uuid", Value: []byte(sameUUID)}}}

			err := handler(context.Background(), r1)
			So(err, ShouldBeNil)

			time.Sleep(100 * time.Millisecond)

			err = handler(context.Background(), r2)
			So(err, ShouldBeNil)

			So(callCount.Load(), ShouldEqual, 1)
		})

		Convey("different UUIDs for same Key are both processed", func() {
			key := []byte("key-3")
			r1 := &kgo.Record{Key: key, Value: []byte("payload1"), Headers: []kgo.RecordHeader{{Key: "uuid", Value: []byte(uuid.New().String())}}}
			r2 := &kgo.Record{Key: key, Value: []byte("payload2"), Headers: []kgo.RecordHeader{{Key: "uuid", Value: []byte(uuid.New().String())}}}

			err := handler(context.Background(), r1)
			So(err, ShouldBeNil)
			time.Sleep(100 * time.Millisecond)
			err = handler(context.Background(), r2)
			So(err, ShouldBeNil)

			So(callCount.Load(), ShouldEqual, 2)
		})

		Convey("fallback to offset: duplicate message (same Topic:Partition:Offset, no UUID) is dropped", func() {
			r1 := &kgo.Record{Topic: "t", Partition: 0, Offset: 1, Key: []byte("key-4")}
			r2 := &kgo.Record{Topic: "t", Partition: 0, Offset: 1, Key: []byte("key-4")}

			err := handler(context.Background(), r1)
			So(err, ShouldBeNil)
			time.Sleep(100 * time.Millisecond)

			err = handler(context.Background(), r2)
			So(err, ShouldBeNil)

			So(callCount.Load(), ShouldEqual, 1)
		})

		Convey("disabled dedup passes all messages through", func() {
			disabledCfg := cfg
			disabledCfg.Enabled = false

			noDedup, middlewareerr := Deduplication(disabledCfg)
			So(middlewareerr, ShouldBeNil)

			var passCount atomic.Int64
			passHandler := noDedup(func(ctx context.Context, r *kgo.Record) error {
				passCount.Add(1)
				return nil
			})

			key := []byte("key-5")
			sameUUID := uuid.New().String()
			for range 3 {
				err := passHandler(context.Background(), &kgo.Record{
					Key:     key,
					Value:   []byte("x"),
					Headers: []kgo.RecordHeader{{Key: "uuid", Value: []byte(sameUUID)}},
				})
				So(err, ShouldBeNil)
			}
			So(passCount.Load(), ShouldEqual, 3)
		})
	})
}

func TestNonRetryableError(t *testing.T) {
	Convey("NonRetryableError", t, func() {
		var callCount atomic.Int64

		retryMiddleware := Retry(RetryConfig{
			MaxRetries:      3,
			InitialInterval: 10 * time.Millisecond,
			Multiplier:      1,
			MaxInterval:     50 * time.Millisecond,
		})

		handler := retryMiddleware(func(ctx context.Context, r *kgo.Record) error {
			callCount.Add(1)
			return NewNonRetryableError(errors.New("validation failed"))
		})

		r := &kgo.Record{Value: []byte("{}")}
		err := handler(context.Background(), r)

		So(err, ShouldNotBeNil)
		So(callCount.Load(), ShouldEqual, 1)
	})
}

func TestRetryMiddleware(t *testing.T) {
	Convey("RetryMiddleware", t, func() {
		const maxRetries = 3

		retryCfg := RetryConfig{
			MaxRetries:      maxRetries,
			InitialInterval: 10 * time.Millisecond,
			Multiplier:      1,
			MaxInterval:     50 * time.Millisecond,
		}

		Convey("retries up to MaxRetries on transient error", func() {
			var callCount atomic.Int64

			retryMiddleware := Retry(retryCfg)
			handler := retryMiddleware(func(ctx context.Context, r *kgo.Record) error {
				callCount.Add(1)
				return errors.New("transient error")
			})

			r := &kgo.Record{Value: []byte("{}")}
			err := handler(context.Background(), r)

			So(err, ShouldNotBeNil)
			So(callCount.Load(), ShouldEqual, int64(maxRetries+1))
		})

		Convey("succeeds on second attempt", func() {
			var callCount atomic.Int64

			retryMiddleware := Retry(retryCfg)
			handler := retryMiddleware(func(ctx context.Context, r *kgo.Record) error {
				n := callCount.Add(1)
				if n < 2 {
					return errors.New("temporary")
				}
				return nil
			})

			r := &kgo.Record{Value: []byte("{}")}
			err := handler(context.Background(), r)
			So(err, ShouldBeNil)
			So(callCount.Load(), ShouldEqual, 2)
		})
	})
}

func TestDLQMiddleware(t *testing.T) {
	env, ok := setupRedpanda(t)
	if !ok {
		return
	}
	defer env.cleanup()

	Convey("DLQ middleware", t, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		dlqTopic := "test-dlq"
		mainTopic := "test-main-dlq"
		mainGroup := fmt.Sprintf("main-group-%d", time.Now().UnixMilli())
		dlqGroup := fmt.Sprintf("dlq-group-%d", time.Now().UnixMilli())

		dlqProducerClient, err := NewClient(env.brokers, kgo.AllowAutoTopicCreation())
		So(err, ShouldBeNil)
		defer dlqProducerClient.Close()

		dlqMiddleware := DLQ(dlqProducerClient, dlqTopic)

		retryMiddleware := Retry(RetryConfig{
			MaxRetries:      2,
			InitialInterval: 10 * time.Millisecond,
			Multiplier:      1,
			MaxInterval:     50 * time.Millisecond,
		})

		dlqConsumerClient, err := NewClient(env.brokers,
			kgo.ConsumerGroup(dlqGroup),
			kgo.ConsumeTopics(dlqTopic),
			kgo.AllowAutoTopicCreation(),
		)
		So(err, ShouldBeNil)
		defer dlqConsumerClient.Close()

		dlqReceived := make(chan *kgo.Record, 10)
		dlqConsumer := NewConsumer(dlqConsumerClient, slog.Default(), func(ctx context.Context, r *kgo.Record) error {
			dlqReceived <- r
			return nil
		})

		dlqDone := make(chan struct{})
		go func() {
			defer close(dlqDone)
			_ = dlqConsumer.Run(ctx)
		}()
		defer func() {
			cancel()
			<-dlqDone
		}()

		mainConsumerClient, err := NewClient(env.brokers,
			kgo.ConsumerGroup(mainGroup),
			kgo.ConsumeTopics(mainTopic),
			kgo.AllowAutoTopicCreation(),
		)
		So(err, ShouldBeNil)
		defer mainConsumerClient.Close()

		var processCount atomic.Int64

		handler := dlqMiddleware(retryMiddleware(func(ctx context.Context, r *kgo.Record) error {
			processCount.Add(1)
			return errors.New("always fails")
		}))

		mainConsumer := NewConsumer(mainConsumerClient, slog.Default(), handler)

		mainDone := make(chan struct{})
		go func() {
			defer close(mainDone)
			_ = mainConsumer.Run(ctx)
		}()
		defer func() {
			cancel()
			<-mainDone
		}()

		cfg := config.KafkaConfig{
			SchemaRegistryURL: env.schemaRegistryURL,
		}

		codec, err := NewSerdeCodec(ctx, cfg.SchemaRegistryURL, SchemaRawLinkUpdateEvent)
		So(err, ShouldBeNil)

		pubClient, err := NewClient(env.brokers, kgo.AllowAutoTopicCreation())
		So(err, ShouldBeNil)
		defer pubClient.Close()

		publisher := NewPublisher(pubClient, codec)

		Convey("message exhausting retries lands in DLQ", func() {
			err = publisher.Publish(ctx, mainTopic, nil, &kafkadomain.RawLinkUpdateEvent{
				ID:  99,
				URL: "https://github.com/org/fail",
			})
			So(err, ShouldBeNil)

			dlqMsgs, received := waitForMessages(dlqReceived, 1, kafkaWaitForMessageTimeout)
			So(received, ShouldBeTrue)
			So(dlqMsgs, ShouldHaveLength, 1)

			So(processCount.Load(), ShouldEqual, 3)
		})
	})
}

func TestInvalidMessageHandling(t *testing.T) {
	env, ok := setupRedpanda(t)
	if !ok {
		return
	}
	defer env.cleanup()

	Convey("TC-1.2: Invalid message format handling", t, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		mainTopic := "test-invalid-msg"
		dlqTopic := "test-invalid-msg-dlq"
		mainGroup := fmt.Sprintf("main-inv-%d", time.Now().UnixMilli())
		dlqGroup := fmt.Sprintf("dlq-inv-%d", time.Now().UnixMilli())

		dlqProducerClient, err := NewClient(env.brokers, kgo.AllowAutoTopicCreation())
		So(err, ShouldBeNil)
		defer dlqProducerClient.Close()

		dlqConsumerClient, err := NewClient(env.brokers,
			kgo.ConsumerGroup(dlqGroup),
			kgo.ConsumeTopics(dlqTopic),
			kgo.AllowAutoTopicCreation(),
		)
		So(err, ShouldBeNil)
		defer dlqConsumerClient.Close()

		dlqReceived := make(chan *kgo.Record, 10)
		dlqConsumer := NewConsumer(dlqConsumerClient, slog.Default(), func(ctx context.Context, r *kgo.Record) error {
			dlqReceived <- r
			return nil
		})

		dlqDone := make(chan struct{})
		go func() {
			defer close(dlqDone)
			_ = dlqConsumer.Run(ctx)
		}()
		defer func() {
			cancel()
			<-dlqDone
		}()

		codec, err := NewSerdeCodec(ctx, env.schemaRegistryURL, SchemaRawLinkUpdateEvent)
		So(err, ShouldBeNil)

		mainConsumerClient, err := NewClient(env.brokers,
			kgo.ConsumerGroup(mainGroup),
			kgo.ConsumeTopics(mainTopic),
			kgo.AllowAutoTopicCreation(),
		)
		So(err, ShouldBeNil)
		defer mainConsumerClient.Close()

		var processCount atomic.Int64
		validReceived := make(chan *kafkadomain.RawLinkUpdateEvent, 10)

		handler := DLQ(dlqProducerClient, dlqTopic)(
			Retry(RetryConfig{
				MaxRetries:      2,
				InitialInterval: 10 * time.Millisecond,
				Multiplier:      1,
				MaxInterval:     50 * time.Millisecond,
			})(func(ctx context.Context, r *kgo.Record) error {
				processCount.Add(1)
				var event kafkadomain.RawLinkUpdateEvent
				if err := codec.Decode(r.Value, &event); err != nil {
					return NewNonRetryableError(err)
				}
				validReceived <- &event
				return nil
			}),
		)

		mainConsumer := NewConsumer(mainConsumerClient, slog.Default(), handler)

		mainDone := make(chan struct{})
		go func() {
			defer close(mainDone)
			_ = mainConsumer.Run(ctx)
		}()
		defer func() {
			cancel()
			<-mainDone
		}()

		rawPubClient, err := NewClient(env.brokers, kgo.AllowAutoTopicCreation())
		So(err, ShouldBeNil)
		defer rawPubClient.Close()

		Convey("invalid message is sent to DLQ, not retried excessively, and consumer stays alive", func() {
			brokenRec := &kgo.Record{
				Topic: mainTopic,
				Value: []byte(`{"invalid": "json"}`),
			}
			So(rawPubClient.ProduceSync(ctx, brokenRec).FirstErr(), ShouldBeNil)

			dlqMsgs, received := waitForMessages(dlqReceived, 1, 30*time.Second)
			So(received, ShouldBeTrue)
			So(dlqMsgs, ShouldHaveLength, 1)

			So(processCount.Load(), ShouldEqual, 1)

			validPubClient, err := NewClient(env.brokers, kgo.AllowAutoTopicCreation())
			So(err, ShouldBeNil)
			defer validPubClient.Close()

			publisher := NewPublisher(validPubClient, codec)

			validEvent := &kafkadomain.RawLinkUpdateEvent{
				ID:          100,
				URL:         "https://valid.url",
				Description: "valid",
				TgChatIds:   []int64{1},
			}
			So(publisher.Publish(ctx, mainTopic, nil, validEvent), ShouldBeNil)

			validMsgs, validReceivedOk := waitForMessages(validReceived, 1, 30*time.Second)
			So(validReceivedOk, ShouldBeTrue)
			So(validMsgs, ShouldHaveLength, 1)
			So(validMsgs[0].ID, ShouldEqual, 100)
		})
	})
}
