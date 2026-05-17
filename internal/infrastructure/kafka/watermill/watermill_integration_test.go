package watermill

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IBM/sarama"
	wm "github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	mclient "github.com/moby/moby/client"
	. "github.com/smartystreets/goconvey/convey"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/redpanda"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/domain"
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

	probeCfg := sarama.NewConfig()
	probeCfg.Version = sarama.V3_6_0_0
	probeCfg.Net.DialTimeout = 3 * time.Second
	probeCfg.Net.ReadTimeout = 3 * time.Second
	probeCfg.Net.WriteTimeout = 3 * time.Second
	probeCfg.Metadata.Retry.Max = 0
	probeCfg.Metadata.Timeout = 3 * time.Second

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		client, err := sarama.NewClient([]string{broker}, probeCfg)
		if err == nil {
			_ = client.Close()
			t.Logf("✅ kafka broker ready: %s", broker)
			return true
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

func newLogger() wm.LoggerAdapter {
	return NewWatermillLogger(nil)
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

		log := newLogger()
		topic := "test-round-trip"

		publisher, err := NewKafkaPublisher(log, env.brokers...)
		So(err, ShouldBeNil)
		defer publisher.Close()

		avroMarshaler, err := NewAvroMarshaler(ctx, env.schemaRegistryURL)
		So(err, ShouldBeNil)

		eventBus, err := NewEventBus(topic, publisher, avroMarshaler)
		So(err, ShouldBeNil)

		router, err := NewWatermillRouter(log)
		So(err, ShouldBeNil)

		received := make(chan *domain.LinkUpdateEvent, 10)

		eventProcessor, err := NewWatermillHandlers(
			router,
			log,
			topic,
			NewKafkaSubscriberFactory(log, env.brokers...),
			avroMarshaler,
		)
		So(err, ShouldBeNil)

		err = eventProcessor.AddHandlers(
			cqrs.NewEventHandler("HandleLinkUpdate", func(_ context.Context, e *domain.LinkUpdateEvent) error {
				received <- e
				return nil
			}),
		)
		So(err, ShouldBeNil)

		routerDone := make(chan struct{})
		go func() {
			defer close(routerDone)
			_ = router.Run(ctx)
		}()
		defer func() {
			cancel()
			<-routerDone
		}()

		select {
		case <-router.Running():
		case <-ctx.Done():
			t.Fatal("router did not start in time")
		}

		Convey("published message is received by consumer", func() {
			event := &domain.LinkUpdateEvent{
				ID:          42,
				URL:         "https://github.com/org/repo",
				Description: "new commit",
				TgChatIds:   []int64{100, 200},
			}

			err = eventBus.Publish(ctx, event)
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
				err = eventBus.Publish(ctx, &domain.LinkUpdateEvent{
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
			Timeout:     5 * time.Second,
			CacheTTL:    1 * time.Minute,
			NumCounters: 1000,
			MaxCost:     1 << 20,
			BufferItems: 64,
		}

		dedup, err := NewDeduplicationMiddleware(cfg)
		So(err, ShouldBeNil)

		var callCount atomic.Int64

		handler := dedup(func(msg *message.Message) ([]*message.Message, error) {
			callCount.Add(1)
			return nil, nil
		})

		Convey("first message is processed", func() {
			msg := message.NewMessage(wm.NewUUID(), []byte("payload"))
			_, handlererr := handler(msg)
			So(handlererr, ShouldBeNil)
			So(callCount.Load(), ShouldEqual, 1)
		})

		Convey("duplicate message (same UUID) is dropped", func() {
			uuid := wm.NewUUID()
			msg1 := message.NewMessage(uuid, []byte("payload"))
			msg2 := message.NewMessage(uuid, []byte("payload"))

			_, handlererr := handler(msg1)
			So(handlererr, ShouldBeNil)

			time.Sleep(100 * time.Millisecond)

			_, handlererr = handler(msg2)
			So(handlererr, ShouldBeNil)

			So(callCount.Load(), ShouldEqual, 1)
		})

		Convey("different UUIDs are both processed", func() {
			msg1 := message.NewMessage(wm.NewUUID(), []byte("payload"))
			msg2 := message.NewMessage(wm.NewUUID(), []byte("payload"))

			_, handlererr := handler(msg1)
			So(handlererr, ShouldBeNil)
			time.Sleep(100 * time.Millisecond)
			_, handlererr = handler(msg2)
			So(handlererr, ShouldBeNil)

			So(callCount.Load(), ShouldEqual, 2)
		})

		Convey("disabled dedup passes all messages through", func() {
			disabledCfg := cfg
			disabledCfg.Enabled = false

			noDedup, middlewareerr := NewDeduplicationMiddleware(disabledCfg)
			So(middlewareerr, ShouldBeNil)

			var passCount atomic.Int64
			passHandler := noDedup(func(_ *message.Message) ([]*message.Message, error) {
				passCount.Add(1)
				return nil, nil
			})

			uuid := wm.NewUUID()
			for range 3 {
				_, handlererr := passHandler(message.NewMessage(uuid, []byte("x")))
				So(handlererr, ShouldBeNil)
			}
			So(passCount.Load(), ShouldEqual, 3)
		})
	})
}

func TestNonRetryableError(t *testing.T) {
	Convey("NonRetryableError", t, func() {
		var callCount atomic.Int64

		retryMiddleware := NewRetryMiddleware(newLogger(), RetryConfig{
			MaxRetries:      3,
			InitialInterval: 10 * time.Millisecond,
			Multiplier:      1,
			MaxInterval:     50 * time.Millisecond,
		})

		handler := retryMiddleware(func(_ *message.Message) ([]*message.Message, error) {
			callCount.Add(1)
			return nil, NewNonRetryableError(errors.New("validation failed"))
		})

		msg := message.NewMessage(wm.NewUUID(), []byte("{}"))
		_, err := handler(msg)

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

			retryMiddleware := NewRetryMiddleware(newLogger(), retryCfg)
			handler := retryMiddleware(func(_ *message.Message) ([]*message.Message, error) {
				callCount.Add(1)
				return nil, errors.New("transient error")
			})

			msg := message.NewMessage(wm.NewUUID(), []byte("{}"))
			_, err := handler(msg)

			So(err, ShouldNotBeNil)
			So(callCount.Load(), ShouldEqual, int64(maxRetries+1))
		})

		Convey("succeeds on second attempt", func() {
			var callCount atomic.Int64

			retryMiddleware := NewRetryMiddleware(newLogger(), retryCfg)
			handler := retryMiddleware(func(_ *message.Message) ([]*message.Message, error) {
				n := callCount.Add(1)
				if n < 2 {
					return nil, errors.New("temporary")
				}
				return nil, nil
			})

			msg := message.NewMessage(wm.NewUUID(), []byte("{}"))
			_, err := handler(msg)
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

		log := newLogger()
		dlqTopic := "test-dlq"
		mainTopic := "test-main-dlq"

		dlqMiddleware, err := NewDLQMiddleware(log, dlqTopic, env.brokers...)
		So(err, ShouldBeNil)

		retryMiddleware := middleware.Retry{
			MaxRetries:      2,
			InitialInterval: 10 * time.Millisecond,
			Multiplier:      1,
			MaxInterval:     50 * time.Millisecond,
			Logger:          log,
		}.Middleware

		dlqSubscriber, err := NewKafkaSubscriberFactory(log, env.brokers...)("dlq-checker")
		So(err, ShouldBeNil)
		defer dlqSubscriber.Close()

		dlqMessages, err := dlqSubscriber.Subscribe(ctx, dlqTopic)
		So(err, ShouldBeNil)

		avroMarshaler, err := NewAvroMarshaler(ctx, env.schemaRegistryURL)
		So(err, ShouldBeNil)

		router, err := NewWatermillRouter(log)
		So(err, ShouldBeNil)

		var processCount atomic.Int64

		eventProcessor, err := NewWatermillHandlers(
			router,
			log,
			mainTopic,
			NewKafkaSubscriberFactory(log, env.brokers...),
			avroMarshaler,
			dlqMiddleware,
			retryMiddleware,
		)
		So(err, ShouldBeNil)

		err = eventProcessor.AddHandlers(
			cqrs.NewEventHandler("AlwaysFail", func(_ context.Context, _ *domain.LinkUpdateEvent) error {
				processCount.Add(1)
				return errors.New("always fails")
			}),
		)
		So(err, ShouldBeNil)

		publisher, err := NewKafkaPublisher(log, env.brokers...)
		So(err, ShouldBeNil)
		defer publisher.Close()

		eventBus, err := NewEventBus(mainTopic, publisher, avroMarshaler)
		So(err, ShouldBeNil)

		routerCtx, routerCancel := context.WithCancel(ctx)
		routerDone := make(chan struct{})
		go func() {
			defer close(routerDone)
			_ = router.Run(routerCtx)
		}()
		defer func() {
			routerCancel()
			<-routerDone
		}()

		select {
		case <-router.Running():
		case <-ctx.Done():
			t.Fatal("router did not start in time")
		}

		Convey("message exhausting retries lands in DLQ", func() {
			err = eventBus.Publish(ctx, &domain.LinkUpdateEvent{
				ID:  99,
				URL: "https://github.com/org/fail",
			})
			So(err, ShouldBeNil)

			dlqMsgs, received := waitForMessages(dlqMessages, 1, kafkaWaitForMessageTimeout)
			So(received, ShouldBeTrue)
			So(dlqMsgs, ShouldHaveLength, 1)
			So(processCount.Load(), ShouldEqual, 3)
		})
	})
}
