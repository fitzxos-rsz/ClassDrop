package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App   AppConfig
	DB    DBConfig
	Redis RedisConfig
}

type AppConfig struct {
	Env                 string
	Port                string
	Name                string
	ReadTimeout         time.Duration
	WriteTimeout        time.Duration
	BodyLimit           int
	CORSOrigin          string
	RateLimitMax        int
	RateLimitExpiration time.Duration
	Timezone            string
}

type DBConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

func (d *DBConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Name, d.SSLMode,
	)
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

func (r *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%s", r.Host, r.Port)
}

func Load() (*Config, error) {
	// Intenta cargar .env de forma opcional (en Docker las env vars vienen del entorno)
	_ = godotenv.Load()

	cfg := &Config{
		App: AppConfig{
			Env:                 getEnv("APP_ENV", "development"),
			Port:                getEnv("APP_PORT", "8080"),
			Name:                getEnv("APP_NAME", "plataforma-web"),
			ReadTimeout:         getEnvDuration("APP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:        getEnvDuration("APP_WRITE_TIMEOUT", 10*time.Second),
			BodyLimit:           getEnvInt("APP_BODY_LIMIT", 4*1024*1024), // 4MB
			CORSOrigin:          getEnv("APP_CORS_ORIGIN", "http://localhost:5173"),
			RateLimitMax:        getEnvInt("APP_RATE_LIMIT_MAX", 100),
			RateLimitExpiration: getEnvDuration("APP_RATE_LIMIT_EXPIRATION", 1*time.Minute),
			Timezone:            getEnv("TIMEZONE", "UTC"),
		},
		DB: DBConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "5432"),
			User:            getEnv("DB_USER", "plataforma"),
			Password:        getEnv("DB_PASSWORD", "plataforma_secret"),
			Name:            getEnv("DB_NAME", "plataforma_db"),
			SSLMode:         getEnv("DB_SSLMODE", "disable"),
			MaxConns:        int32(getEnvInt("DB_MAX_CONNS", 25)),
			MinConns:        int32(getEnvInt("DB_MIN_CONNS", 5)),
			MaxConnLifetime: getEnvDuration("DB_MAX_CONN_LIFETIME", 1*time.Hour),
			MaxConnIdleTime: getEnvDuration("DB_MAX_CONN_IDLE_TIME", 30*time.Minute),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuración inválida: %w", err)
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	validEnvs := map[string]bool{"development": true, "production": true, "test": true}
	if !validEnvs[strings.ToLower(c.App.Env)] {
		return fmt.Errorf("APP_ENV debe ser 'development', 'production' o 'test', recibido: %s", c.App.Env)
	}

	if c.App.Port == "" {
		return fmt.Errorf("APP_PORT no puede estar vacío")
	}

	if portNum, err := strconv.Atoi(c.App.Port); err != nil || portNum < 1 || portNum > 65535 {
		return fmt.Errorf("APP_PORT inválido: %s", c.App.Port)
	}

	if c.DB.Host == "" || c.DB.User == "" || c.DB.Name == "" {
		return fmt.Errorf("DB_HOST, DB_USER y DB_NAME son requeridos")
	}

	if c.Redis.Host == "" {
		return fmt.Errorf("REDIS_HOST es requerido")
	}

	return nil
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return defaultVal
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if dur, err := time.ParseDuration(val); err == nil {
			return dur
		}
	}
	return defaultVal
}
