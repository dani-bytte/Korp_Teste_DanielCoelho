package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultServiceName = "faturamento-service"
	defaultHTTPPort    = "8082"
	defaultStockURL    = "http://localhost:8081"
	requiredDSNEnvKey  = "FATURAMENTO_DB_DSN"
)

type Config struct {
	ServiceName              string
	HTTPPort                 string
	DatabaseDSN              string
	EstoqueServiceBaseURL    string
	StockServiceTimeout      time.Duration
	AllowedOrigins           []string
	RateLimitRequests        int
	RateLimitWindow          time.Duration
	ErrorResponseMinDuration time.Duration
}

func Load() (Config, error) {
	loadLocalEnvFiles()

	databaseDSN := strings.TrimSpace(os.Getenv(requiredDSNEnvKey))
	if databaseDSN == "" {
		return Config{}, fmt.Errorf("missing required env %s", requiredDSNEnvKey)
	}

	httpPort := firstNonEmpty(
		strings.TrimSpace(os.Getenv("FATURAMENTO_HTTP_PORT")),
		strings.TrimSpace(os.Getenv("HTTP_PORT")),
		defaultHTTPPort,
	)

	estoqueServiceBaseURL := firstNonEmpty(
		strings.TrimSpace(os.Getenv("ESTOQUE_SERVICE_BASE_URL")),
		defaultStockURL,
	)

	stockServiceTimeout, err := durationWithDefault("STOCK_SERVICE_TIMEOUT", 5*time.Second)
	if err != nil {
		return Config{}, err
	}

	rateLimitRequests, err := intWithDefault("RATE_LIMIT_REQUESTS", 0)
	if err != nil {
		return Config{}, err
	}

	rateLimitWindow, err := durationWithDefault("RATE_LIMIT_WINDOW", time.Minute)
	if err != nil {
		return Config{}, err
	}

	errorResponseMinDuration, err := durationWithDefault("ERROR_RESPONSE_MIN_DURATION", 0)
	if err != nil {
		return Config{}, err
	}

	allowedOrigins := splitCSVWithDefault(os.Getenv("ALLOWED_ORIGINS"), []string{"http://localhost:4200"})
	if len(allowedOrigins) == 0 {
		return Config{}, fmt.Errorf("ALLOWED_ORIGINS must contain at least one origin")
	}

	return Config{
		ServiceName:              firstNonEmpty(strings.TrimSpace(os.Getenv("SERVICE_NAME")), defaultServiceName),
		HTTPPort:                 httpPort,
		DatabaseDSN:              databaseDSN,
		EstoqueServiceBaseURL:    estoqueServiceBaseURL,
		StockServiceTimeout:      stockServiceTimeout,
		AllowedOrigins:           allowedOrigins,
		RateLimitRequests:        rateLimitRequests,
		RateLimitWindow:          rateLimitWindow,
		ErrorResponseMinDuration: errorResponseMinDuration,
	}, nil
}

func intWithDefault(key string, defaultValue int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid value for %s: %w", key, err)
	}

	if parsed < 0 {
		return 0, fmt.Errorf("%s must be greater than or equal to zero", key)
	}

	return parsed, nil
}

func durationWithDefault(key string, defaultValue time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return defaultValue, nil
	}

	parsed, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid value for %s: %w", key, err)
	}

	if parsed < 0 {
		return 0, fmt.Errorf("%s must be greater than or equal to zero", key)
	}

	return parsed, nil
}

func splitCSVWithDefault(raw string, defaultValue []string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return defaultValue
	}

	parts := strings.Split(trimmed, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if origin != "" {
			result = append(result, origin)
		}
	}

	return result
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}

func loadLocalEnvFiles() {
	candidates := []string{".env", "../.env", "../../.env"}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			_ = godotenv.Load(candidate)
		}
	}
}
