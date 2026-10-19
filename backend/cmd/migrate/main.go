package main

import (
	"context"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"plataformaweb/backend/config"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	db, err := goose.OpenDBWithDriver("postgres", cfg.DB.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	goose.SetBaseFS(nil)
	if err := goose.UpContext(context.Background(), db, "backend/database/migrations"); err != nil {
		log.Fatal(err)
	}
}
