package agent

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	mclient "github.com/moby/moby/client"
	. "github.com/smartystreets/goconvey/convey"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/redpanda"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	kafkadomain "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/domain"
	franzgo "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/kafka/franz-go"
	"go.uber.org/fx"
)

const kafkaBrokerReadyTimeout = 5 * time.Minute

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
		cleanup:           func() { _ = container.Terminate(context.Background()) },
	}, true
}

type testTopics struct {
	raw       string
	processed string
	dlq       string
}

func createTopics(t *testing.T, ctx context.Context, adm *kadm.Client, topics testTopics) {
	t.Helper()

	retentionMs := "86400000"
	retentionMsDlq := "604800000"
	minISR := "1"

	mainCfg := map[string]*string{
		"retention.ms":        &retentionMs,
		"min.insync.replicas": &minISR,
	}
	dlqCfg := map[string]*string{
		"retention.ms": &retentionMsDlq,
	}

	_, err := adm.CreateTopics(ctx, 3, 1, mainCfg, topics.raw, topics.processed)
	if err != nil {
		t.Fatalf("create main topics: %v", err)
	}
	_, err = adm.CreateTopics(ctx, 1, 1, dlqCfg, topics.dlq)
	if err != nil {
		t.Fatalf("create dlq topic: %v", err)
	}
}

func makeAgentConfig(env kafkaEnv, topics testTopics, group string) config.AgentConfig {
	return config.AgentConfig{
		Kafka: config.KafkaConfig{
			Brokers:           env.brokers,
			SchemaRegistryURL: env.schemaRegistryURL,
			Topic:             topics.raw,
			SubTopic:          topics.processed,
			ConsumerGroup:     group,
			DLQTopic:          topics.dlq,
			Deduplication:     config.DeduplicationConfig{Enabled: false},
			Relay:             config.RelayConfig{MaxRetries: 0},
		},
		Filter: config.FilterConfig{
			StopWords:       []string{"spam", "ads"},
			ExcludedAuthors: []string{"bot-user"},
			MinLength:       20,
		},
		Summarization: config.SummarizationConfig{Threshold: 500},
		Prioritization: config.PrioritizationConfig{
			HighKeywords: []string{"critical", "urgent", "security"},
			LowKeywords:  []string{"minor", "typo", "docs"},
		},
		Grouping: config.GroupingConfig{WindowMs: 2000},
		AI:       config.AIConfig{Enable: false},
	}
}

func startAgentApp(t *testing.T, ctx context.Context, cfg config.AgentConfig) *fx.App {
	t.Helper()

	app := fx.New(
		fx.Provide(
			func() context.Context { return ctx },
			func() config.AgentConfig { return cfg },
			func() *slog.Logger { return slog.Default() },
		),
		KafkaServerModule,
	)

	if err := app.Start(ctx); err != nil {
		t.Fatalf("start app: %v", err)
	}
	return app
}

func makePublisher(t *testing.T, ctx context.Context, env kafkaEnv) *franzgo.Publisher {
	t.Helper()

	codec, err := franzgo.NewSerdeCodec(ctx, env.schemaRegistryURL, franzgo.SchemaRawLinkUpdateEvent)
	if err != nil {
		t.Fatalf("raw codec: %v", err)
	}
	cl, err := franzgo.NewClient(env.brokers, kgo.AllowAutoTopicCreation())
	if err != nil {
		t.Fatalf("publisher client: %v", err)
	}
	t.Cleanup(cl.Close)
	return franzgo.NewPublisher(cl, codec)
}

func makeReader(
	t *testing.T,
	ctx context.Context,
	env kafkaEnv,
	processedTopic string,
	out chan *kafkadomain.ProcessedLinkUpdateEvent,
) {
	t.Helper()

	codec, err := franzgo.NewSerdeCodec(ctx, env.schemaRegistryURL, franzgo.SchemaProcessedLinkUpdateEvent)
	if err != nil {
		t.Fatalf("processed codec: %v", err)
	}

	cl, err := franzgo.NewClient(env.brokers,
		kgo.ConsumerGroup(fmt.Sprintf("test-reader-%d", time.Now().UnixMilli())),
		kgo.ConsumeTopics(processedTopic),
	)
	if err != nil {
		t.Fatalf("reader client: %v", err)
	}

	handler := func(ctx context.Context, record *kgo.Record) error {
		if len(record.Value) == 0 {
			return nil
		}
		var event kafkadomain.ProcessedLinkUpdateEvent
		if err := codec.Decode(record.Value, &event); err != nil {
			return nil
		}
		out <- &event
		return nil
	}

	reader := franzgo.NewConsumer(cl, slog.Default(), handler)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = reader.Run(ctx)
	}()
	t.Cleanup(func() {
		<-done
		cl.Close()
	})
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

func TestTC31_SuccessfulPublish(t *testing.T) {
	env, ok := setupRedpanda(t)
	if !ok {
		return
	}
	defer env.cleanup()

	Convey("TC-3.1: Успешная публикация обработанного сообщения", t, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		topics := testTopics{
			raw:       "link-raw-updates",
			processed: "link-processed-updates",
			dlq:       "link-raw-updates-dlq",
		}
		group := fmt.Sprintf("test-agent-%d", time.Now().UnixMilli())

		adminCl, err := kgo.NewClient(kgo.SeedBrokers(env.brokers...))
		So(err, ShouldBeNil)
		defer adminCl.Close()
		adm := kadm.NewClient(adminCl)

		createTopics(t, ctx, adm, topics)

		cfg := makeAgentConfig(env, topics, group)
		app := startAgentApp(t, ctx, cfg)
		defer app.Stop(context.Background())

		received := make(chan *kafkadomain.ProcessedLinkUpdateEvent, 10)
		makeReader(t, ctx, env, topics.processed, received)

		time.Sleep(5 * time.Second)

		publisher := makePublisher(t, ctx, env)

		err = publisher.Publish(ctx, topics.raw, nil, &kafkadomain.RawLinkUpdateEvent{
			ID:          100,
			URL:         "https://github.com/critical-fix",
			Description: "critical security update for production system",
			Author:      "devops",
			TgChatIds:   []int64{42},
		})
		So(err, ShouldBeNil)

		msgs, ok := waitForMessages(received, 1, 10*time.Second)
		So(ok, ShouldBeTrue)
		So(msgs, ShouldHaveLength, 1)
		So(msgs[0].ID, ShouldEqual, 100)
		So(msgs[0].Priority, ShouldEqual, "HIGH")
		So(msgs[0].TgChatIds, ShouldResemble, []int64{42})
		So(msgs[0].Description, ShouldNotBeEmpty)
	})
}

func TestTC32_FilteredMessageNotPublished(t *testing.T) {
	env, ok := setupRedpanda(t)
	if !ok {
		return
	}
	defer env.cleanup()

	Convey("TC-3.2: Отсутствие публикации отфильтрованного сообщения", t, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		topics := testTopics{
			raw:       "link-raw-updates",
			processed: "link-processed-updates",
			dlq:       "link-raw-updates-dlq",
		}
		group := fmt.Sprintf("test-agent-%d", time.Now().UnixMilli())

		adminCl, err := kgo.NewClient(kgo.SeedBrokers(env.brokers...))
		So(err, ShouldBeNil)
		defer adminCl.Close()
		adm := kadm.NewClient(adminCl)

		createTopics(t, ctx, adm, topics)

		cfg := makeAgentConfig(env, topics, group)
		app := startAgentApp(t, ctx, cfg)
		defer app.Stop(context.Background())

		received := make(chan *kafkadomain.ProcessedLinkUpdateEvent, 10)
		makeReader(t, ctx, env, topics.processed, received)

		time.Sleep(5 * time.Second)

		publisher := makePublisher(t, ctx, env)

		err = publisher.Publish(ctx, topics.raw, nil, &kafkadomain.RawLinkUpdateEvent{
			ID:          200,
			URL:         "https://github.com/spam-repo",
			Description: "spam message that is long enough to pass min length filter",
			Author:      "bot-user",
			TgChatIds:   []int64{42},
		})
		So(err, ShouldBeNil)

		err = publisher.Publish(ctx, topics.raw, nil, &kafkadomain.RawLinkUpdateEvent{
			ID:          201,
			URL:         "https://github.com/short-repo",
			Description: "short",
			Author:      "good-user",
			TgChatIds:   []int64{42},
		})
		So(err, ShouldBeNil)

		msgs, ok := waitForMessages(received, 1, 5*time.Second)
		So(ok, ShouldBeFalse)
		So(msgs, ShouldHaveLength, 0)
	})
}
