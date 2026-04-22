package limiter_test

import (
	"sync"
	"testing"
	"time"

	"github.com/pablo/go-expert/technical-challenges/go-rate-limiter/internal/limiter"
)

type fakeStore struct {
	mu      sync.Mutex
	counts  map[string]int64
	expires map[string]time.Time
	blocked map[string]time.Time
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		counts:  make(map[string]int64),
		expires: make(map[string]time.Time),
		blocked: make(map[string]time.Time),
	}
}

func (f *fakeStore) IsBlocked(subject limiter.Subject) (bool, time.Duration, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	now := time.Now()
	key := subjectKey(subject)
	until, ok := f.blocked[key]

	if !ok {
		return false, 0, nil
	}

	if now.After(until) {
		delete(f.blocked, key)
		return false, 0, nil
	}

	return true, until.Sub(now), nil
}

func (f *fakeStore) IncrementAndGet(subject limiter.Subject, window time.Duration) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	now := time.Now()
	key := subjectKey(subject)

	expiresAt, ok := f.expires[key]
	if ok && now.After(expiresAt) {
		delete(f.counts, key)
		delete(f.expires, key)
	}

	f.counts[key]++
	if _, exists := f.expires[key]; !exists {
		f.expires[key] = now.Add(window)
	}

	return f.counts[key], nil
}

func (f *fakeStore) Block(subject limiter.Subject, duration time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	key := subjectKey(subject)
	f.blocked[key] = time.Now().Add(duration)
	delete(f.counts, key)
	delete(f.expires, key)

	return nil
}

func subjectKey(subject limiter.Subject) string {
	return string(subject.Kind) + ":" + subject.Value
}

func TestServiceBlocksAfterLimit(t *testing.T) {
	store := newFakeStore()
	service := limiter.NewService(store, 2, 5, nil, 50*time.Millisecond, time.Second)

	first, err := service.Evaluate("127.0.0.1", "")
	if err != nil {
		t.Fatalf("unexpected error on first evaluate: %v", err)
	}
	if !first.Allowed {
		t.Fatalf("expected first request to be allowed")
	}

	second, err := service.Evaluate("127.0.0.1", "")
	if err != nil {
		t.Fatalf("unexpected error on second evaluate: %v", err)
	}
	if !second.Allowed {
		t.Fatalf("expected second request to be allowed")
	}

	third, err := service.Evaluate("127.0.0.1", "")
	if err != nil {
		t.Fatalf("unexpected error on third evaluate: %v", err)
	}
	if third.Allowed {
		t.Fatalf("expected third request to be blocked")
	}
	if third.Message != limiter.BlockedMessage {
		t.Fatalf("unexpected message: %s", third.Message)
	}
}

func TestServiceTokenHasPrecedenceOverIP(t *testing.T) {
	store := newFakeStore()
	service := limiter.NewService(store, 1, 3, map[string]int{"my-token": 4}, time.Second, time.Second)

	for i := 0; i < 4; i++ {
		decision, err := service.Evaluate("10.0.0.1", "my-token")
		if err != nil {
			t.Fatalf("unexpected error at request %d: %v", i+1, err)
		}
		if !decision.Allowed {
			t.Fatalf("expected request %d with token to be allowed", i+1)
		}
	}

	blocked, err := service.Evaluate("10.0.0.1", "my-token")
	if err != nil {
		t.Fatalf("unexpected error on overflow request: %v", err)
	}
	if blocked.Allowed {
		t.Fatalf("expected overflow request with token to be blocked")
	}
}
