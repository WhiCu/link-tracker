package config

import "time"

const defaultDelayedStop = 1500 * time.Millisecond

type DelayedStop struct {
	Delay time.Duration
}

func NewDelayedStop() DelayedStop {
	return DelayedStop{Delay: defaultDelayedStop}
}
