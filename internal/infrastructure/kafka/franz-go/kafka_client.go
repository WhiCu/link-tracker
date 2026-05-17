package franzgo

import (
	"errors"
	"fmt"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	requestRetries            = 20
	dialTimeoutDuration       = 10 * time.Second
	requestTimeoutOverhead    = 10 * time.Second
	connIdleTimeoutDuration   = 20 * time.Second
	metadataMaxAgeDuration    = 5 * time.Minute
	metadataMinAgeDuration    = 5 * time.Second
	recordDeliveryTimeoutDur  = 30 * time.Second
	produceRequestTimeoutDur  = 10 * time.Second
	fetchMaxWaitDuration      = 5 * time.Second
	fetchMaxBytes             = 50 << 20
	fetchMaxPartitionBytes    = 1 << 20
	autoCommitIntervalDur     = 5 * time.Second
	sessionTimeoutDuration    = 45 * time.Second
	rebalanceTimeoutDuration  = 60 * time.Second
	heartbeatIntervalDuration = 3 * time.Second
)

func NewClient(brokers []string, opts ...kgo.Opt) (*kgo.Client, error) {
	if len(brokers) == 0 {
		return nil, errors.New("create kafka client: empty brokers list")
	}

	base := []kgo.Opt{
		kgo.SeedBrokers(brokers...),
		kgo.RequestRetries(requestRetries),
		kgo.DialTimeout(dialTimeoutDuration),
		kgo.RequestTimeoutOverhead(requestTimeoutOverhead),
		kgo.ConnIdleTimeout(connIdleTimeoutDuration),
		kgo.MetadataMaxAge(metadataMaxAgeDuration),
		kgo.MetadataMinAge(metadataMinAgeDuration),

		// Producer
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.RecordDeliveryTimeout(recordDeliveryTimeoutDur),
		kgo.ProduceRequestTimeout(produceRequestTimeoutDur),

		// Consumer
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.FetchMaxWait(fetchMaxWaitDuration),
		kgo.FetchMinBytes(1),
		kgo.FetchMaxBytes(fetchMaxBytes),
		kgo.FetchMaxPartitionBytes(fetchMaxPartitionBytes),
		kgo.AutoCommitInterval(autoCommitIntervalDur),
		kgo.Balancers(kgo.CooperativeStickyBalancer()),
		kgo.SessionTimeout(sessionTimeoutDuration),
		kgo.RebalanceTimeout(rebalanceTimeoutDuration),
		kgo.HeartbeatInterval(heartbeatIntervalDuration),
	}

	cl, err := kgo.NewClient(append(base, opts...)...)
	if err != nil {
		return nil, fmt.Errorf("create franz-go client: %w", err)
	}

	return cl, nil
}
