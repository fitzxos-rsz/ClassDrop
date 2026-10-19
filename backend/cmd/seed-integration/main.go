package main

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"log"
	"plataformaweb/backend/config"
	"plataformaweb/backend/service"
)

func main() {
	cfg, e := config.LoadConfig()
	if e != nil {
		log.Fatal(e)
	}
	c, e := pgx.Connect(context.Background(), cfg.DB.DSN())
	if e != nil {
		log.Fatal(e)
	}
	defer c.Close(context.Background())
	for _, u := range []struct{ n, e, p, r string }{
		{"Profesor integración", "profesor.integration@test.local", "Professor-test-2026", "Profesor"},
		{"Profesor integración dos", "profesor2.integration@test.local", "Professor2-test-2026", "Profesor"},
		{"Administrativo integración", "admin.integration@test.local", "Admin-test-2026", "Administrativo"},
	} {
		h, e := service.HashPassword(u.p)
		if e != nil {
			log.Fatal(e)
		}
		id := uuid.New()
		_, e = c.Exec(context.Background(), `INSERT INTO usuarios(id,nombre,email,password_hash,password_temporal)VALUES($1,$2,$3,$4,false) ON CONFLICT(email) DO NOTHING`, id, u.n, u.e, h)
		if e != nil {
			log.Fatal(e)
		}
		_, e = c.Exec(context.Background(), `INSERT INTO usuario_rol(usuario_id,rol_id) SELECT id,(SELECT id FROM roles WHERE nombre=$2) FROM usuarios WHERE email=$1 ON CONFLICT DO NOTHING`, u.e, u.r)
		if e != nil {
			log.Fatal(e)
		}
	}
}
