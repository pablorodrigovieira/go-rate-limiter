package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/pablo/go-expert/technical-challenges/go-rate-limiter/internal/limiter"
)

type RateLimiter struct {
	service      *limiter.Service
	apiKeyHeader string
}

func NewRateLimiter(service *limiter.Service, apiKeyHeader string) *RateLimiter {
	return &RateLimiter{service: service, apiKeyHeader: apiKeyHeader}
}

func (m *RateLimiter) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimSpace(r.Header.Get(m.apiKeyHeader))
		ip := extractClientIP(r)

		decision, err := m.service.Evaluate(ip, token)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		if !decision.Allowed {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(decision.Message))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func extractClientIP(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}

	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}

	if trimmed := strings.TrimSpace(r.RemoteAddr); trimmed != "" {
		return trimmed
	}

	return "unknown"
}
