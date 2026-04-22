package limiter

import "time"

type Service struct {
	store             Store
	ipLimit           int
	defaultTokenLimit int
	tokenLimits       map[string]int
	blockDuration     time.Duration
	window            time.Duration
}

func NewService(
	store Store,
	ipLimit int,
	defaultTokenLimit int,
	tokenLimits map[string]int,
	blockDuration time.Duration,
	window time.Duration,
) *Service {
	copiedTokenLimits := make(map[string]int, len(tokenLimits))
	for k, v := range tokenLimits {
		copiedTokenLimits[k] = v
	}

	return &Service{
		store:             store,
		ipLimit:           ipLimit,
		defaultTokenLimit: defaultTokenLimit,
		tokenLimits:       copiedTokenLimits,
		blockDuration:     blockDuration,
		window:            window,
	}
}

func (s *Service) Evaluate(ip, token string) (Decision, error) {
	subject := Subject{Kind: KindIP, Value: ip}
	limit := s.ipLimit

	if token != "" {
		subject = Subject{Kind: KindToken, Value: token}
		if custom, ok := s.tokenLimits[token]; ok {
			limit = custom
		} else {
			limit = s.defaultTokenLimit
		}
	}

	blocked, retryAfter, err := s.store.IsBlocked(subject)
	if err != nil {
		return Decision{}, err
	}
	if blocked {
		return Decision{Allowed: false, Message: BlockedMessage, RetryAfter: retryAfter}, nil
	}

	count, err := s.store.IncrementAndGet(subject, s.window)
	if err != nil {
		return Decision{}, err
	}
	if count <= int64(limit) {
		return Decision{Allowed: true}, nil
	}

	if err := s.store.Block(subject, s.blockDuration); err != nil {
		return Decision{}, err
	}

	return Decision{Allowed: false, Message: BlockedMessage, RetryAfter: s.blockDuration}, nil
}
