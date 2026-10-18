package config

import (
	"os"
	"testing"
)

func TestConfigValidation(t *testing.T) {
	t.Run("Valid default configuration sets config.Env", func(t *testing.T) {
		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if Env == nil {
			t.Fatal("expected global config.Env to be set")
		}
		if cfg.App.Port != ":8080" && os.Getenv("APP_PORT") == "" {
			t.Errorf("expected port :8080, got %s", cfg.App.Port)
		}
		if cfg.App.SessionIdleTimeout.Minutes() != 30 {
			t.Errorf("expected default session idle timeout 30m, got %v", cfg.App.SessionIdleTimeout)
		}
	})

	t.Run("Fails if mandatory DB_HOST is missing", func(t *testing.T) {
		cfg := &Config{
			App: AppConfig{Env: "development", Port: ":8080"},
			DB:  DBConfig{Host: "", User: "user", Name: "db"},
			Redis: RedisConfig{Host: "localhost", Port: 6379},
		}
		if err := cfg.Validate(); err == nil {
			t.Errorf("expected error when DB_HOST is empty, got nil")
		}
	})

	t.Run("Fails if mandatory DB_USER is missing", func(t *testing.T) {
		cfg := &Config{
			App: AppConfig{Env: "development", Port: ":8080"},
			DB:  DBConfig{Host: "localhost", User: "", Name: "db"},
			Redis: RedisConfig{Host: "localhost", Port: 6379},
		}
		if err := cfg.Validate(); err == nil {
			t.Errorf("expected error when DB_USER is empty, got nil")
		}
	})

	t.Run("Fails if mandatory DB_NAME is missing", func(t *testing.T) {
		cfg := &Config{
			App: AppConfig{Env: "development", Port: ":8080"},
			DB:  DBConfig{Host: "localhost", User: "user", Name: ""},
			Redis: RedisConfig{Host: "localhost", Port: 6379},
		}
		if err := cfg.Validate(); err == nil {
			t.Errorf("expected error when DB_NAME is empty, got nil")
		}
	})

	t.Run("Fails if mandatory REDIS_HOST is missing", func(t *testing.T) {
		cfg := &Config{
			App: AppConfig{Env: "development", Port: ":8080"},
			DB:  DBConfig{Host: "localhost", User: "user", Name: "db"},
			Redis: RedisConfig{Host: "", Port: 6379},
		}
		if err := cfg.Validate(); err == nil {
			t.Errorf("expected error when REDIS_HOST is empty, got nil")
		}
	})

	t.Run("Fails on invalid environment", func(t *testing.T) {
		cfg := &Config{
			App: AppConfig{Env: "staging_invalid", Port: ":8080"},
			DB:  DBConfig{Host: "localhost", User: "user", Name: "db"},
			Redis: RedisConfig{Host: "localhost", Port: 6379},
		}
		if err := cfg.Validate(); err == nil {
			t.Errorf("expected error for invalid APP_ENV, got nil")
		}
	})

	t.Run("Fails on invalid port", func(t *testing.T) {
		cfg := &Config{
			App: AppConfig{Env: "development", Port: "invalid_port"},
			DB:  DBConfig{Host: "localhost", User: "user", Name: "db"},
			Redis: RedisConfig{Host: "localhost", Port: 6379},
		}
		if err := cfg.Validate(); err == nil {
			t.Errorf("expected error for invalid port, got nil")
		}
	})
}
