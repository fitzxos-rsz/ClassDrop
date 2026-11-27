package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Env es la variable global con la configuración validada del entorno
var Env *Config

type Config struct {
	App   AppConfig
	DB    DBConfig
	Redis RedisConfig
	Port  string // Alias de App.Port para compatibilidad con config.Env.Port
}

func (c *Config) IsProduction() bool {
	return strings.ToLower(c.App.Env) == "production"
}

type AppConfig struct {
	Env                    string
	Port                   string // Garantizado en formato ":8080" para app.Listen
	RawPort                string // Número original de puerto ("8080")
	Name                   string
	ReadTimeout            time.Duration
	WriteTimeout           time.Duration
	BodyLimit              int
	CORSOrigin             string
	RateLimitMax           int
	RateLimitExpiration    time.Duration
	SessionIdleTimeout     time.Duration
	SessionAbsoluteTimeout time.Duration
	SessionCookieSecure    bool
	Timezone               string
	LoginRateLimitMax      int
	LoginRateLimitWindow   time.Duration
	FrontURL               string
	MaxActiveReservations  int
	VencimientoGraciaMin   int
	BootstrapUsername      string
	BootstrapPassword      string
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
	Port     int
	Password string
	DB       int
}

func (r *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// LoadConfig lee las variables de entorno, valida la configuración y asigna la variable global config.Env
func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	rawPort := getEnv("APP_PORT", "8080")
	listenPort := rawPort
	if !strings.HasPrefix(listenPort, ":") {
		listenPort = ":" + listenPort
	}

	cfg := &Config{
		Port: listenPort,
		App: AppConfig{
			Env:                    getEnv("APP_ENV", "development"),
			Port:                   listenPort,
			RawPort:                rawPort,
			Name:                   getEnv("APP_NAME", "plataforma-web"),
			ReadTimeout:            getEnvDuration("APP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:           getEnvDuration("APP_WRITE_TIMEOUT", 10*time.Second),
			BodyLimit:              getEnvInt("APP_BODY_LIMIT", 4*1024*1024), // 4MB
			CORSOrigin:             getEnv("APP_CORS_ORIGIN", "http://localhost:5173"),
			RateLimitMax:           getEnvInt("APP_RATE_LIMIT_MAX", 100),
			RateLimitExpiration:    getEnvDuration("APP_RATE_LIMIT_EXPIRATION", 1*time.Minute),
			SessionIdleTimeout:     getEnvDuration("SESSION_IDLE_TIMEOUT", 30*time.Minute),
			SessionAbsoluteTimeout: getEnvDuration("SESSION_ABSOLUTE_TIMEOUT", 24*time.Hour),
			SessionCookieSecure:    getEnvBool("SESSION_COOKIE_SECURE", strings.EqualFold(getEnv("APP_ENV", "development"), "production")),
			Timezone:               getEnv("TIMEZONE", "UTC"),
			LoginRateLimitMax:      getEnvInt("LOGIN_RATE_LIMIT_MAX", 5),
			LoginRateLimitWindow:   getEnvDuration("LOGIN_RATE_LIMIT_WINDOW", 15*time.Minute),
			FrontURL:               strings.TrimRight(getEnv("FRONT_URL", "http://localhost:5173"), "/"),
			MaxActiveReservations:  getEnvInt("MAX_ACTIVE_RESERVATIONS", 3),
			VencimientoGraciaMin:   getEnvInt("VENCIMIENTO_GRACIA_MIN", 15),
			BootstrapUsername:      strings.TrimSpace(os.Getenv("SUPERADMIN_USERNAME")),
			BootstrapPassword:      os.Getenv("SUPERADMIN_PASSWORD"),
		},
		DB: DBConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "5432"),
			User:            getEnv("DB_USER", "plataforma_app"),
			Password:        getEnv("DB_PASSWORD", "plataforma_secure_pw"),
			Name:            getEnv("DB_NAME", "plataforma_db"),
			SSLMode:         getEnv("DB_SSLMODE", "disable"),
			MaxConns:        getPoolSize("DB_MAX_CONNS", 25),
			MinConns:        getPoolSize("DB_MIN_CONNS", 5),
			MaxConnLifetime: getEnvDuration("DB_MAX_CONN_LIFETIME", 1*time.Hour),
			MaxConnIdleTime: getEnvDuration("DB_MAX_CONN_IDLE_TIME", 30*time.Minute),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuración inválida: %w", err)
	}

	Env = cfg
	return cfg, nil
}

// getPoolSize limita el entero antes de convertirlo al tipo que exige pgx.
func getPoolSize(key string, defaultVal int) int32 {
	value := getEnvInt(key, defaultVal)
	if value < 1 {
		return 1
	}
	if value > 1000 {
		return 1000
	}
	return int32(value)
}

func (c *Config) Validate() error {
	validEnvs := map[string]bool{"development": true, "production": true, "test": true}
	if !validEnvs[strings.ToLower(c.App.Env)] {
		return fmt.Errorf("APP_ENV debe ser 'development', 'production' o 'test', recibido: %s", c.App.Env)
	}

	portClean := strings.TrimPrefix(c.App.Port, ":")
	if portClean == "" {
		return fmt.Errorf("APP_PORT no puede estar vacío")
	}

	if portNum, err := strconv.Atoi(portClean); err != nil || portNum < 1 || portNum > 65535 {
		return fmt.Errorf("APP_PORT inválido: %s", c.App.Port)
	}

	if c.DB.Host == "" || c.DB.User == "" || c.DB.Name == "" {
		return fmt.Errorf("DB_HOST, DB_USER y DB_NAME son requeridos")
	}

	if c.Redis.Host == "" {
		return fmt.Errorf("REDIS_HOST es requerido")
	}
	if c.IsProduction() && c.Redis.Password == "" {
		return fmt.Errorf("REDIS_PASSWORD es requerido en producción")
	}

	if c.Redis.Port < 1 || c.Redis.Port > 65535 {
		return fmt.Errorf("REDIS_PORT inválido: %d", c.Redis.Port)
	}
	if c.App.SessionAbsoluteTimeout < c.App.SessionIdleTimeout {
		return fmt.Errorf("SESSION_ABSOLUTE_TIMEOUT debe ser mayor o igual a SESSION_IDLE_TIMEOUT")
	}
	if c.App.LoginRateLimitMax < 1 || c.App.LoginRateLimitWindow <= 0 {
		return fmt.Errorf("configuración de límite de inicio de sesión inválida")
	}
	if c.App.VencimientoGraciaMin < 0 {
		return fmt.Errorf("VENCIMIENTO_GRACIA_MIN no puede ser negativo")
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

func getEnvBool(key string, defaultVal bool) bool {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if boolVal, err := strconv.ParseBool(val); err == nil {
			return boolVal
		}
	}
	return defaultVal
}
