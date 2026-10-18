package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"plataformaweb/backend/config"
)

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
