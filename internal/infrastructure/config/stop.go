package config

import "time"

type DelayedStop struct {
	Delay time.Duration
}

func NewDelayedStop() DelayedStop {
	return DelayedStop{Delay: 1_500 * time.Millisecond}
}
