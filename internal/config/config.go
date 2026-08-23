package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddress       string
	DatabaseURL       string
	RequestTimeout    time.Duration
	ShutdownTimeout   time.Duration
	AccessTokenTTL    time.Duration
	RefreshTokenTTL   time.Duration
	TokenSigningKey   string
	AllowedOrigin     string
	RateLimitPerMin   int
	MaxUploadBytes    int64
	DataDirectory     string
	WorkerConcurrency int
}

type Lookup func(string) (string, bool)

type environment struct {
	lookup Lookup
	errors []error
}

func Load() (Config, error) {
	return FromLookup(os.LookupEnv)
}

func FromLookup(lookup Lookup) (Config, error) {
	source := &environment{lookup: lookup}
	result := Config{
		HTTPAddress:       source.text("HTTP_ADDRESS", ":8080"),
		DatabaseURL:       source.text("DATABASE_URL", ""),
		RequestTimeout:    source.period("REQUEST_TIMEOUT", 5*time.Second),
		ShutdownTimeout:   source.period("SHUTDOWN_TIMEOUT", 10*time.Second),
		AccessTokenTTL:    source.period("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL:   source.period("REFRESH_TOKEN_TTL", 7*24*time.Hour),
		TokenSigningKey:   source.text("TOKEN_SIGNING_KEY", "local-development-key-change-me"),
		AllowedOrigin:     source.text("ALLOWED_ORIGIN", "http://localhost:5173"),
		RateLimitPerMin:   source.whole("RATE_LIMIT_PER_MINUTE", 120),
		MaxUploadBytes:    int64(source.whole("MAX_UPLOAD_BYTES", 4<<20)),
		DataDirectory:     source.text("DATA_DIRECTORY", "./var/data"),
		WorkerConcurrency: source.whole("WORKER_CONCURRENCY", 2),
	}
	if len(source.errors) > 0 {
		return Config{}, errors.Join(source.errors...)
	}
	checks := []struct {
		failed  bool
		message string
	}{
		{len(result.TokenSigningKey) < 24, "TOKEN_SIGNING_KEY must contain at least 24 characters"},
		{result.RequestTimeout <= 0 || result.ShutdownTimeout <= 0, "request and shutdown timeouts must be positive"},
		{result.AccessTokenTTL <= 0 || result.AccessTokenTTL >= result.RefreshTokenTTL, "access TTL must be positive and shorter than refresh TTL"},
		{result.RateLimitPerMin <= 0, "rate limit must be positive"},
		{result.MaxUploadBytes < 1024, "upload limit must be at least 1024 bytes"},
		{result.WorkerConcurrency < 1 || result.WorkerConcurrency > 32, "worker concurrency must be between 1 and 32"},
		{!strings.HasPrefix(result.HTTPAddress, ":") && !strings.Contains(result.HTTPAddress, ":"), "HTTP_ADDRESS must contain a port"},
	}
	for _, check := range checks {
		if check.failed {
			return Config{}, errors.New(check.message)
		}
	}
	return result, nil
}

func (e *environment) text(name, fallback string) string {
	value, present := e.lookup(name)
	if !present || strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func (e *environment) period(name string, fallback time.Duration) time.Duration {
	raw, present := e.lookup(name)
	if !present || strings.TrimSpace(raw) == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		e.errors = append(e.errors, fmt.Errorf("%s is not a duration: %w", name, err))
		return fallback
	}
	return value
}

func (e *environment) whole(name string, fallback int) int {
	raw, present := e.lookup(name)
	if !present || strings.TrimSpace(raw) == "" {
		return fallback
	}
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		e.errors = append(e.errors, fmt.Errorf("%s is not an integer: %w", name, err))
		return fallback
	}
	return int(value)
}
