//go:build integration

package database

import (
	"context"
	"os"
	"testing"

	"plataformaweb/backend/config"
)

// TestPostgresAndRedisIntegration is intentionally opt-in: it requires real
// services, supplied through the normal DB_* and REDIS_* environment variables.
func TestPostgresAndRedisIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 with PostgreSQL and Redis available")
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	pg, err := NewPostgres(context.Background(), &cfg.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer pg.Close()
	if err := pg.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	r, err := NewRedisClient(context.Background(), &cfg.Redis)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}
