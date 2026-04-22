package main

import (
	"log"
	"net/http"
	"time"

	"github.com/pablo/go-expert/technical-challenges/go-rate-limiter/internal/config"
	"github.com/pablo/go-expert/technical-challenges/go-rate-limiter/internal/limiter"
	"github.com/pablo/go-expert/technical-challenges/go-rate-limiter/internal/middleware"
	"github.com/pablo/go-expert/technical-challenges/go-rate-limiter/internal/store"
)

func main() {
	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	redisStore := store.NewRedisRateLimiterStore(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)

	defer func() {
		if closeErr := redisStore.Close(); closeErr != nil {
			log.Printf("failed to close redis connection: %v", closeErr)
		}
	}()

	rateLimiter := limiter.NewService(
		redisStore,
		cfg.IPRateLimit,
		cfg.TokenRateLimit,
		cfg.TokenLimits,
		time.Duration(cfg.BlockDurationSeconds)*time.Second,
		time.Duration(cfg.RateLimitWindowSeconds)*time.Second,
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	handler := middleware.NewRateLimiter(rateLimiter, cfg.APIKeyHeader).Handle(mux)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("server running on port %s", cfg.Port)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server stopped with error: %v", err)
	}
}
