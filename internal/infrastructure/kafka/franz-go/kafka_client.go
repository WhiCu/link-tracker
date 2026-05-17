package franzgo

import (
	"errors"
	"fmt"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

func NewClient(brokers []string, opts ...kgo.Opt) (*kgo.Client, error) {
	if len(brokers) == 0 {
		return nil, errors.New("create kafka client: empty brokers list")
	}

	base := []kgo.Opt{
		kgo.SeedBrokers(brokers...),
		kgo.RequestRetries(20),
		kgo.DialTimeout(10 * time.Second),
		kgo.RequestTimeoutOverhead(10 * time.Second),
		kgo.ConnIdleTimeout(20 * time.Second),
		kgo.MetadataMaxAge(5 * time.Minute),
		kgo.MetadataMinAge(5 * time.Second),

		// Producer
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.RecordDeliveryTimeout(30 * time.Second),
		kgo.ProduceRequestTimeout(10 * time.Second),

		// Consumer
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.FetchMaxWait(5 * time.Second),
		kgo.FetchMinBytes(1),
		kgo.FetchMaxBytes(50 << 20),
		kgo.FetchMaxPartitionBytes(1 << 20),
		kgo.AutoCommitInterval(5 * time.Second),
		kgo.Balancers(kgo.CooperativeStickyBalancer()),
		kgo.SessionTimeout(45 * time.Second),
		kgo.RebalanceTimeout(60 * time.Second),
		kgo.HeartbeatInterval(3 * time.Second),
	}

	cl, err := kgo.NewClient(append(base, opts...)...)
	if err != nil {
		return nil, fmt.Errorf("create franz-go client: %w", err)
	}

	return cl, nil
}
