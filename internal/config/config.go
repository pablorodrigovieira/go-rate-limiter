package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Port                   string
	RedisAddr              string
	RedisPassword          string
	RedisDB                int
	IPRateLimit            int
	TokenRateLimit         int
	TokenLimits            map[string]int
	BlockDurationSeconds   int
	RateLimitWindowSeconds int
	APIKeyHeader           string
}

func LoadConfig(path string) (*Config, error) {
	viper.SetConfigFile(path + "/.env")
	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil && !os.IsNotExist(err) && !errors.As(err, &viper.ConfigFileNotFoundError{}) {
		return nil, err
	}

	tokenLimits, err := parseTokenLimits(viper.GetString("TOKEN_LIMITS"))
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Port:                   envString("PORT", "8080"),
		RedisAddr:              envString("REDIS_ADDR", "redis:6379"),
		RedisPassword:          envString("REDIS_PASSWORD", ""),
		RedisDB:                envInt("REDIS_DB", 0),
		IPRateLimit:            envInt("IP_RATE_LIMIT", 10),
		TokenRateLimit:         envInt("TOKEN_RATE_LIMIT", 100),
		TokenLimits:            tokenLimits,
		BlockDurationSeconds:   envInt("BLOCK_DURATION_SECONDS", 300),
		RateLimitWindowSeconds: envInt("RATE_LIMIT_WINDOW_SECONDS", 1),
		APIKeyHeader:           envString("API_KEY_HEADER", "API_KEY"),
	}

	if cfg.IPRateLimit <= 0 {
		return nil, fmt.Errorf("IP_RATE_LIMIT must be greater than 0")
	}
	if cfg.TokenRateLimit <= 0 {
		return nil, fmt.Errorf("TOKEN_RATE_LIMIT must be greater than 0")
	}
	if cfg.BlockDurationSeconds <= 0 {
		return nil, fmt.Errorf("BLOCK_DURATION_SECONDS must be greater than 0")
	}
	if cfg.RateLimitWindowSeconds <= 0 {
		return nil, fmt.Errorf("RATE_LIMIT_WINDOW_SECONDS must be greater than 0")
	}
	if strings.TrimSpace(cfg.APIKeyHeader) == "" {
		return nil, fmt.Errorf("API_KEY_HEADER cannot be empty")
	}

	return cfg, nil
}

func envString(key, fallback string) string {
	val := strings.TrimSpace(viper.GetString(key))

	if val == "" {
		return fallback
	}

	return val
}

func envInt(key string, fallback int) int {
	val := strings.TrimSpace(viper.GetString(key))
	if val == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}

	return parsed
}

func parseTokenLimits(raw string) (map[string]int, error) {
	limits := make(map[string]int)
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return limits, nil
	}

	parts := strings.Split(raw, ",")
	for _, part := range parts {
		entry := strings.TrimSpace(part)
		if entry == "" {
			continue
		}

		keyValue := strings.Split(entry, ":")
		if len(keyValue) != 2 {
			return nil, fmt.Errorf("invalid TOKEN_LIMITS entry: %s", entry)
		}

		token := strings.TrimSpace(keyValue[0])
		if token == "" {
			return nil, fmt.Errorf("invalid TOKEN_LIMITS token in entry: %s", entry)
		}

		limit, err := strconv.Atoi(strings.TrimSpace(keyValue[1]))
		if err != nil || limit <= 0 {
			return nil, fmt.Errorf("invalid TOKEN_LIMITS limit in entry: %s", entry)
		}

		limits[token] = limit
	}

	return limits, nil
}
