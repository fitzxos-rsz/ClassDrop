package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"plataformaweb/backend/config"
)

// Pinger define la interfaz para comprobar la conectividad
type Pinger interface {
	Ping(ctx context.Context) error
}

// Redis es la instancia global para health checks
var Redis Pinger

// RedisPubSub comparte la conexión de Redis ya configurada para eventos
// efímeros. Las operaciones críticas no dependen de este canal.
var RedisPubSub redis.UniversalClient

type RedisClient struct {
	RDB *redis.Client
}

func NewRedisClient(ctx context.Context, cfg *config.RedisConfig) (*RedisClient, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctxTimeout).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("error de conexión con Redis: %w", err)
	}

	return &RedisClient{RDB: rdb}, nil
}

func (c *RedisClient) Ping(ctx context.Context) error {
	ctxTimeout, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return c.RDB.Ping(ctxTimeout).Err()
}

func (c *RedisClient) Close() error {
	if c.RDB != nil {
		return c.RDB.Close()
	}
	return nil
}

// StoragePinger adapta una conexión de storage/redis/v3 a la interfaz Pinger
type StoragePinger struct {
	GetClient func() redis.UniversalClient
}

func (s *StoragePinger) Ping(ctx context.Context) error {
	if s == nil || s.GetClient == nil {
		return fmt.Errorf("cliente de redis no configurado")
	}
	client := s.GetClient()
	if client == nil {
		return fmt.Errorf("conexión de redis no disponible")
	}
	return client.Ping(ctx).Err()
}
