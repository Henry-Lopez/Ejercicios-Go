package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr                string
	AllowedOrigins      []string
	AccessTTL           time.Duration
	RefreshTTL          time.Duration
	KeyRotationInterval time.Duration
	CSRFAuthKey         []byte
	RateMax             int
	RateWindow          time.Duration
	LogLevel            slog.Level
}

func FromEnv() Config {
	get := func(k, def string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return def
	}
	atoi := func(k string, def int) int {
		if v, err := strconv.Atoi(get(k, "")); err == nil {
			return v
		}
		return def
	}
	atod := func(k string, def time.Duration) time.Duration {
		if v, err := time.ParseDuration(get(k, "")); err == nil {
			return v
		}
		return def
	}

	level := new(slog.Level)
	if err := level.UnmarshalText([]byte(get("LOG_LEVEL", "INFO"))); err != nil {
		*level = slog.LevelInfo
	}

	return Config{
		Addr:                get("ADDR", ":8080"),
		AllowedOrigins:      strings.Split(get("CORS_ORIGINS", "http://localhost:5173"), ","),
		AccessTTL:           atod("ACCESS_TTL", 5*time.Minute),
		RefreshTTL:          atod("REFRESH_TTL", 720*time.Hour),
		KeyRotationInterval: atod("ROTATE_EVERY", 12*time.Hour),
		CSRFAuthKey:         []byte(get("CSRF_AUTH_KEY", "0123456789abcdef0123456789abcdef")),
		RateMax:             atoi("RATE_MAX", 60),
		RateWindow:          atod("RATE_WINDOW", time.Minute),
		LogLevel:            *level,
	}
}
