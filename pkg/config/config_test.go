package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("DATABASE_URL", "postgres://test:test@localhost:5432/test")
	os.Setenv("MAX_PASTE_SIZE", "2097152")
	os.Setenv("BASE_URL", "https://example.com")
	os.Setenv("REDIS_ADDR", "redis:6379")
	os.Setenv("CACHE_TTL", "10m")

	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("MAX_PASTE_SIZE")
		os.Unsetenv("BASE_URL")
		os.Unsetenv("REDIS_ADDR")
		os.Unsetenv("CACHE_TTL")
	}()

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("expected port 9090, got %s", cfg.Port)
	}
	if cfg.DatabaseURL != "postgres://test:test@localhost:5432/test" {
		t.Errorf("unexpected database URL: %s", cfg.DatabaseURL)
	}
	if cfg.MaxPasteSize != 2097152 {
		t.Errorf("expected max paste size 2097152, got %d", cfg.MaxPasteSize)
	}
	if cfg.BaseURL != "https://example.com" {
		t.Errorf("expected base URL https://example.com, got %s", cfg.BaseURL)
	}
	if cfg.RedisAddr != "redis:6379" {
		t.Errorf("expected redis addr redis:6379, got %s", cfg.RedisAddr)
	}
	if cfg.CacheTTL != 10*time.Minute {
		t.Errorf("expected cache TTL 10m, got %v", cfg.CacheTTL)
	}
}

func TestLoad_Defaults(t *testing.T) {
	os.Unsetenv("PORT")
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("MAX_PASTE_SIZE")
	os.Unsetenv("BASE_URL")
	os.Unsetenv("REDIS_ADDR")
	os.Unsetenv("CACHE_TTL")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.MaxPasteSize != 1048576 {
		t.Errorf("expected default max paste size 1048576, got %d", cfg.MaxPasteSize)
	}
	if cfg.BaseURL != "http://localhost:8080" {
		t.Errorf("expected default base URL http://localhost:8080, got %s", cfg.BaseURL)
	}
	if cfg.RedisAddr != "localhost:6379" {
		t.Errorf("expected default redis addr localhost:6379, got %s", cfg.RedisAddr)
	}
	if cfg.CacheTTL != 5*time.Minute {
		t.Errorf("expected default cache TTL 5m, got %v", cfg.CacheTTL)
	}
}
