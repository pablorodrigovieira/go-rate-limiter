package limiter

import "time"

const BlockedMessage = "you have reached the maximum number of requests or actions allowed within a certain time frame"

type Kind string

const (
	KindIP    Kind = "ip"
	KindToken Kind = "token"
)

type Subject struct {
	Kind  Kind
	Value string
}

type Decision struct {
	Allowed    bool
	Message    string
	RetryAfter time.Duration
}

type Store interface {
	IsBlocked(subject Subject) (bool, time.Duration, error)
	IncrementAndGet(subject Subject, window time.Duration) (int64, error)
	Block(subject Subject, duration time.Duration) error
}
