package watermill

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/IBM/sarama"
	wm "github.com/ThreeDotsLabs/watermill"
	kafka "github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
)

var KafkaMarshaler = kafka.DefaultMarshaler{}

var CQRSMarshaler = cqrs.JSONMarshaler{GenerateName: cqrs.StructName}

func NewWatermillLogger(log *slog.Logger) wm.LoggerAdapter {
	if log == nil {
		log = slog.Default()
	}

	return wm.NewSlogLoggerWithLevelMapping(log, map[slog.Level]slog.Level{
		slog.LevelInfo: slog.LevelDebug,
	})
}

func NewSaramaConfig() *sarama.Config {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V3_6_0_0

	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Retry.Max = 5
	cfg.Producer.Return.Successes = true
	cfg.Producer.Return.Errors = true

	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest
	cfg.Consumer.Offsets.AutoCommit.Enable = false

	return cfg
}

func NewEventBus(log wm.LoggerAdapter, topic string, schemaRegistryURL string, brokers ...string) (*cqrs.EventBus, *kafka.Publisher, error) {
	//TODO: в отдельную функцию
	avroMarshaler, err := NewAvroMarshaler(context.TODO(), schemaRegistryURL)
	if err != nil {
		return nil, nil, fmt.Errorf("create avro marshaler: %w", err)
	}

	publisher, err := kafka.NewPublisher(
		kafka.PublisherConfig{
			Brokers:               brokers,
			Marshaler:             kafka.DefaultMarshaler{},
			OverwriteSaramaConfig: NewSaramaConfig(),
		},
		log,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("create kafka publisher: %w", err)
	}

	eventBus, err := cqrs.NewEventBusWithConfig(
		publisher,
		cqrs.EventBusConfig{
			GeneratePublishTopic: func(params cqrs.GenerateEventPublishTopicParams) (string, error) {
				return topic, nil
			},
			Marshaler: avroMarshaler,
		},
	)
	if err != nil {
		_ = publisher.Close()
		return nil, nil, fmt.Errorf("create event bus: %w", err)
	}

	return eventBus, publisher, nil
}

func NewWatermillRouter(log wm.LoggerAdapter) (*message.Router, error) {
	router, err := message.NewRouter(message.RouterConfig{}, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create router: %w", err)
	}
	router.AddMiddleware(middleware.Recoverer)

	return router, nil
}

type RetryConfig struct {
	MaxRetries int
	DLQTopic   string
}

func NewWatermillHandlers(
	router *message.Router,
	log wm.LoggerAdapter,
	topic string,
	retryCfg RetryConfig,
	schemaRegistryURL string,
	brokers ...string,
) (*cqrs.EventProcessor, error) {

	avroMarshaler, err := NewAvroMarshaler(context.TODO(), schemaRegistryURL)
	if err != nil {
		return nil, fmt.Errorf("create avro marshaler: %w", err)
	}

	dlqMiddleware, err := newDLQMiddleware(log, retryCfg.DLQTopic, brokers...)
	if err != nil {
		return nil, fmt.Errorf("create dlq middleware: %w", err)
	}
	router.AddMiddleware(
		middleware.Retry{
			MaxRetries:      retryCfg.MaxRetries,
			InitialInterval: 500 * time.Millisecond,
			Multiplier:      2,
			MaxInterval:     30 * time.Second,
			Logger:          log,
			ShouldRetry: func(params middleware.RetryParams) bool {
				var nonRetry *NonRetryableError
				if errors.As(params.Err, &nonRetry) {
					return false
				}
				return true
			},
		}.Middleware,

		dlqMiddleware,
	)

	eventProcessor, err := cqrs.NewEventProcessorWithConfig(
		router,
		cqrs.EventProcessorConfig{
			GenerateSubscribeTopic: func(params cqrs.EventProcessorGenerateSubscribeTopicParams) (string, error) {
				return topic, nil
			},
			SubscriberConstructor: func(params cqrs.EventProcessorSubscriberConstructorParams) (message.Subscriber, error) {
				return kafka.NewSubscriber(
					kafka.SubscriberConfig{
						OverwriteSaramaConfig: NewSaramaConfig(),
						Brokers:               brokers,
						Unmarshaler:           KafkaMarshaler,
						ConsumerGroup:         params.EventName,
					},
					log,
				)
			},
			Marshaler: avroMarshaler,
			Logger:    log,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create event processor: %w", err)
	}

	return eventProcessor, nil
}

func newDLQMiddleware(log wm.LoggerAdapter, dlqTopic string, brokers ...string) (message.HandlerMiddleware, error) {
	dlqPublisher, err := kafka.NewPublisher(
		kafka.PublisherConfig{
			Brokers:               brokers,
			Marshaler:             kafka.DefaultMarshaler{},
			OverwriteSaramaConfig: NewSaramaConfig(),
		},
		log,
	)
	if err != nil {
		return nil, fmt.Errorf("create dlq publisher: %w", err)
	}

	poisonQueue, err := middleware.PoisonQueue(dlqPublisher, dlqTopic)
	if err != nil {
		_ = dlqPublisher.Close()
		return nil, fmt.Errorf("create poison queue: %w", err)
	}
	return poisonQueue, nil

}
