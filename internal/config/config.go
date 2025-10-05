package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/roxasz/ilits/pkg/clock"
)


type Config struct {
	App      AppConfig
	Server   ServerConfig
	Database DatabaseConfig
	SecondaryDatabase *DatabaseConfig
	Security SecurityConfig
}


type AppConfig struct {
	Name    string
	Env     string
	Version string
	Clock   clock.Clock
}


type ServerConfig struct {
	Host           string
	Port           int
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	IdleTimeout    time.Duration
	GracefulPeriod time.Duration
	MaxHeaderBytes int
}


type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	TimeZone        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	DialTimeout     time.Duration
}


type SecurityConfig struct {
	AllowedOrigins    []string
	AllowedMethods    []string
	AllowedHeaders    []string
	ExposedHeaders    []string
	RateLimitRPS      float64
	RateLimitBurst    int
	TrustedProxies    []string
	EnforceHTTPS      bool
	EnableRequestLog  bool
	EnablePprof       bool
	EnableCompression bool
}


func Load() (*Config, error) {
	primaryDefaults := DatabaseConfig{
		Host:            "localhost",
		Port:            5432,
		User:            "postgres",
		Password:        "postgres",
		Name:            "ilits",
		SSLMode:         "disable",
		TimeZone:        "Asia/Jakarta",
		MaxOpenConns:    50,
		MaxIdleConns:    10,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: 30 * time.Minute,
		DialTimeout:     5 * time.Second,
	}

	cfg := &Config{
		App: AppConfig{
			Name:    getEnv("APP_NAME", "ilits-api"),
			Env:     getEnv("APP_ENV", "development"),
			Version: getEnv("APP_VERSION", "0.1.0"),
			Clock:   clock.System(),
		},
		Server: ServerConfig{
			Host:           getEnv("SERVER_HOST", "0.0.0.0"),
			Port:           getEnvAsInt("SERVER_PORT", 8080),
			ReadTimeout:    getEnvAsDuration("SERVER_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:   getEnvAsDuration("SERVER_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:    getEnvAsDuration("SERVER_IDLE_TIMEOUT", 60*time.Second),
			GracefulPeriod: getEnvAsDuration("SERVER_GRACEFUL_TIMEOUT", 20*time.Second),
			MaxHeaderBytes: getEnvAsInt("SERVER_MAX_HEADER_BYTES", 1<<20),
		},
		Database: loadDatabaseConfig("DB_", primaryDefaults),
		Security: SecurityConfig{
			AllowedOrigins:    getEnvAsSlice("CORS_ALLOWED_ORIGINS", []string{"*"}),
			AllowedMethods:    getEnvAsSlice("CORS_ALLOWED_METHODS", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
			AllowedHeaders:    getEnvAsSlice("CORS_ALLOWED_HEADERS", []string{"Authorization", "Content-Type", "X-Request-ID"}),
			ExposedHeaders:    getEnvAsSlice("CORS_EXPOSED_HEADERS", []string{"X-Request-ID"}),
			RateLimitRPS:      getEnvAsFloat("RATE_LIMIT_RPS", 30),
			RateLimitBurst:    getEnvAsInt("RATE_LIMIT_BURST", 100),
			TrustedProxies:    getEnvAsSlice("TRUSTED_PROXIES", nil),
			EnforceHTTPS:      getEnvAsBool("SECURE_ENFORCE_HTTPS", false),
			EnableRequestLog:  getEnvAsBool("ENABLE_REQUEST_LOG", true),
			EnablePprof:       getEnvAsBool("ENABLE_PPROF", false),
			EnableCompression: getEnvAsBool("ENABLE_COMPRESSION", true),
		},
	}

	if hasAnyEnv(
		"SECONDARY_DB_HOST",
		"SECONDARY_DB_PORT",
		"SECONDARY_DB_USER",
		"SECONDARY_DB_PASSWORD",
		"SECONDARY_DB_NAME",
		"SECONDARY_DB_SSL_MODE",
		"SECONDARY_DB_TIMEZONE",
	) {
		secondaryDefaults := cfg.Database
		secondary := loadDatabaseConfig("SECONDARY_DB_", secondaryDefaults)
		cfg.SecondaryDatabase = &secondary
	}

	return cfg, nil
}


func (s ServerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}


func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s", d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode, d.TimeZone)
}

func getEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	if value, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value, ok := os.LookupEnv(key); ok {
		switch strings.ToLower(value) {
		case "true", "1", "yes", "y":
			return true
		case "false", "0", "no", "n":
			return false
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value, ok := os.LookupEnv(key); ok {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func getEnvAsSlice(key string, defaultValue []string) []string {
	if value, ok := os.LookupEnv(key); ok {
		parts := strings.Split(value, ",")
		out := make([]string, 0, len(parts))
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed == "" {
				continue
			}
			out = append(out, trimmed)
		}
		if len(out) == 0 {
			return defaultValue
		}
		return out
	}
	return defaultValue
}

func loadDatabaseConfig(prefix string, defaults DatabaseConfig) DatabaseConfig {
	return DatabaseConfig{
		Host:            getEnv(prefix+"HOST", defaults.Host),
		Port:            getEnvAsInt(prefix+"PORT", defaults.Port),
		User:            getEnv(prefix+"USER", defaults.User),
		Password:        getEnv(prefix+"PASSWORD", defaults.Password),
		Name:            getEnv(prefix+"NAME", defaults.Name),
		SSLMode:         getEnv(prefix+"SSL_MODE", defaults.SSLMode),
		TimeZone:        getEnv(prefix+"TIMEZONE", defaults.TimeZone),
		MaxOpenConns:    getEnvAsInt(prefix+"MAX_OPEN_CONNS", defaults.MaxOpenConns),
		MaxIdleConns:    getEnvAsInt(prefix+"MAX_IDLE_CONNS", defaults.MaxIdleConns),
		ConnMaxLifetime: getEnvAsDuration(prefix+"CONN_MAX_LIFETIME", defaults.ConnMaxLifetime),
		ConnMaxIdleTime: getEnvAsDuration(prefix+"CONN_MAX_IDLE_TIME", defaults.ConnMaxIdleTime),
		DialTimeout:     getEnvAsDuration(prefix+"DIAL_TIMEOUT", defaults.DialTimeout),
	}
}

func hasAnyEnv(keys ...string) bool {
	for _, key := range keys {
		if _, ok := os.LookupEnv(key); ok {
			return true
		}
	}
	return false
}
