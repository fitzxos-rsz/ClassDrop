package database

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"plataformaweb/backend/config"
)

// DB es la instancia global del pool de conexiones a PostgreSQL
var DB *Postgres

type Postgres struct {
	Pool *pgxpool.Pool
}

// ConnectDB conecta a la base de datos usando la configuración de config.Env
func ConnectDB() *Postgres {
	if config.Env == nil {
		if _, err := config.LoadConfig(); err != nil {
			log.Fatalf("Error al cargar configuración en ConnectDB: %v", err)
		}
	}

	ctx := context.Background()
	pg, err := NewPostgres(ctx, &config.Env.DB)
	if err != nil {
		log.Fatalf("Error conectando a PostgreSQL: %v", err)
	}

	DB = pg
	return pg
}

func NewPostgres(ctx context.Context, cfg *config.DBConfig) (*Postgres, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("error al parsear configuración de base de datos: %w", err)
	}

	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime
	if config.Env != nil {
		grace := strconv.Itoa(config.Env.App.VencimientoGraciaMin)
		poolCfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
			_, err := conn.Exec(ctx, "SELECT set_config('app.vencimiento_gracia_min', $1, false)", grace)
			return err
		}
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctxTimeout, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("error al crear pool de conexiones: %w", err)
	}

	if err := pool.Ping(ctxTimeout); err != nil {
		pool.Close()
		return nil, fmt.Errorf("error de conexión con PostgreSQL: %w", err)
	}

	return &Postgres{Pool: pool}, nil
}

func (p *Postgres) Ping(ctx context.Context) error {
	if p == nil || p.Pool == nil {
		return fmt.Errorf("conexión de postgres no disponible")
	}
	ctxTimeout, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return p.Pool.Ping(ctxTimeout)
}

func (p *Postgres) Close() {
	if p.Pool != nil {
		p.Pool.Close()
	}
}
