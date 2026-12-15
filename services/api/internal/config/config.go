package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv          string
	BaseURL         string
	Port            string
	DatabaseURL     string
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	MinCohortSize   int
	DemoMode        bool
	LogLevel        string
	CookieSecure    bool
	RunMigrations   bool
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:      env("APP_ENV", "development"),
		BaseURL:     env("APP_BASE_URL", "http://localhost:8080"),
		Port:        env("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		LogLevel:    env("LOG_LEVEL", "info"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}

	var err error
	cfg.MinCohortSize, err = strconv.Atoi(env("MIN_COHORT_SIZE", "10"))
	if err != nil || cfg.MinCohortSize < 2 {
		return Config{}, errors.New("MIN_COHORT_SIZE must be at least 2")
	}

	cfg.AccessTokenTTL, err = lifetime("ACCESS_TOKEN_TTL_MINUTES", "15", time.Minute)
	if err != nil {
		return Config{}, err
	}

	cfg.RefreshTokenTTL, err = lifetime("REFRESH_TOKEN_TTL_HOURS", "24", time.Hour)
	if err != nil {
		return Config{}, err
	}

	for key, field := range map[string]*bool{
		"DEMO_MODE": &cfg.DemoMode, "COOKIE_SECURE": &cfg.CookieSecure, "RUN_MIGRATIONS": &cfg.RunMigrations,
	} {
		*field, err = strconv.ParseBool(env(key, "false"))
		if err != nil {
			return Config{}, fmt.Errorf("%s must be a boolean", key)
		}
	}

	base, err := url.Parse(cfg.BaseURL)
	if err != nil || base.Hostname() == "" || (base.Scheme != "http" && base.Scheme != "https") ||
		base.User != nil || strings.ContainsAny(cfg.BaseURL, "?#") || (base.Path != "" && base.Path != "/") {
		return Config{}, errors.New("APP_BASE_URL must be an HTTP(S) origin without a path, query or fragment")
	}

	cfg.BaseURL = base.Scheme + "://" + base.Host
	if cfg.Production() {
		if cfg.DemoMode {
			return Config{}, errors.New("DEMO_MODE must be false in production")
		}
		cfg.CookieSecure = true
		if len(cfg.JWTSecret) < 32 || cfg.JWTSecret == "dev-only-change-me-in-production" {
			return Config{}, errors.New("JWT_SECRET must be at least 32 bytes and different from the demo secret in production")
		}
		if base.Scheme != "https" {
			return Config{}, errors.New("APP_BASE_URL must use https in production")
		}
	}

	return cfg, nil
}

func (c Config) Production() bool {
	return c.AppEnv == "production"
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}

	return fallback
}

func lifetime(key, fallback string, unit time.Duration) (time.Duration, error) {
	n, err := strconv.ParseInt(env(key, fallback), 10, 64)
	if err != nil || n <= 0 || n > (1<<63-1)/int64(unit) {
		return 0, fmt.Errorf("%s must be a positive integer within the supported duration", key)
	}

	return time.Duration(n) * unit, nil
}
