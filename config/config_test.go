package config

import (
	"os"
	"testing"
)

func TestConfigValidation(t *testing.T) {
	t.Run("Valid default configuration", func(t *testing.T) {
		cfg, err := Load()
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if cfg.App.Port != "8080" && os.Getenv("APP_PORT") == "" {
			t.Errorf("expected port 8080, got %s", cfg.App.Port)
		}
	})

	t.Run("Invalid environment", func(t *testing.T) {
		cfg := &Config{
			App: AppConfig{
				Env:  "staging_invalid",
				Port: "8080",
			},
			DB: DBConfig{
				Host: "localhost",
				User: "usr",
				Name: "db",
			},
			Redis: RedisConfig{
				Host: "localhost",
			},
		}
		if err := cfg.Validate(); err == nil {
			t.Errorf("expected error for invalid APP_ENV, got nil")
		}
	})

	t.Run("Invalid port", func(t *testing.T) {
		cfg := &Config{
			App: AppConfig{
				Env:  "development",
				Port: "99999",
			},
			DB: DBConfig{
				Host: "localhost",
				User: "usr",
				Name: "db",
			},
			Redis: RedisConfig{
				Host: "localhost",
			},
		}
		if err := cfg.Validate(); err == nil {
			t.Errorf("expected error for invalid port, got nil")
		}
	})
}
