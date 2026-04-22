package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pablo/go-expert/technical-challenges/go-rate-limiter/internal/limiter"
	"github.com/pablo/go-expert/technical-challenges/go-rate-limiter/internal/middleware"
)

type middlewareFakeStore struct {
	count int64
}

func (f *middlewareFakeStore) IsBlocked(subject limiter.Subject) (bool, time.Duration, error) {
	return false, 0, nil
}

func (f *middlewareFakeStore) IncrementAndGet(subject limiter.Subject, window time.Duration) (int64, error) {
	f.count++
	return f.count, nil
}

func (f *middlewareFakeStore) Block(subject limiter.Subject, duration time.Duration) error {
	return nil
}

func TestMiddlewareReturns429WhenBlocked(t *testing.T) {
	store := &middlewareFakeStore{}
	service := limiter.NewService(store, 1, 1, nil, time.Second, time.Second)
	ratelimiter := middleware.NewRateLimiter(service, "API_KEY")

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	handler := ratelimiter.Handle(next)

	firstReq := httptest.NewRequest(http.MethodGet, "/", nil)
	firstReq.RemoteAddr = "127.0.0.1:1234"
	firstRec := httptest.NewRecorder()
	handler.ServeHTTP(firstRec, firstReq)

	if firstRec.Code != http.StatusOK {
		t.Fatalf("expected first request status 200, got %d", firstRec.Code)
	}

	secondReq := httptest.NewRequest(http.MethodGet, "/", nil)
	secondReq.RemoteAddr = "127.0.0.1:1234"
	secondRec := httptest.NewRecorder()
	handler.ServeHTTP(secondRec, secondReq)

	if secondRec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status 429, got %d", secondRec.Code)
	}
	if strings.TrimSpace(secondRec.Body.String()) != limiter.BlockedMessage {
		t.Fatalf("unexpected response message: %s", secondRec.Body.String())
	}
}
