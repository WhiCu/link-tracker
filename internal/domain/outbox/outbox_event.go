package outbox

import "time"

type Event struct {
	ID        int64
	Topic     string
	Payload   []byte
	CreatedAt time.Time
}
