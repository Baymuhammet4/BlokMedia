package config

import (
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"sync"
)

var (
	cfg  BlokConfig
	once sync.Once
)

// Ensure StockServiceConfig implements Config interface.
var _ Config = (*BlokConfig)(nil)

// Config interface provides methods to a retrieve a configuration values for stocks service.
type Config interface {
	Address() string
	SrvConfig() ServerConfig
	DBConfig() PostgresConfig
}

type BlokConfig struct {
	Server   ServerConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	Jwt      Jwt
	ApiKey   ApiKey
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type ServerConfig struct {
	ServiceName string
	Host        string
	Port        string
	EndPoint    string
	Env         string
}

type PostgresConfig struct {
	Host     string
	Port     string
	DBName   string
	User     string
	Password string
	SslMode  string
}

type Jwt struct {
	SecretKey string
}

type ApiKey struct {
	Key string
}

func LoadConfig() *BlokConfig {
	once.Do(func() {
		cfg = BlokConfig{
			Server: ServerConfig{
				Host:     getEnv("APP_HOST", ""),
				Port:     getEnv("APP_PORT", ""),
				EndPoint: getEnv("APP_ENDPOINT", ""),
				Env:      getEnv("ENV", ""),
			},
			Postgres: PostgresConfig{
				Host:     getEnv("POSTGRES_HOST", ""),
				Port:     getEnv("POSTGRES_PORT", ""),
				DBName:   getEnv("POSTGRES_DB", ""),
				User:     getEnv("POSTGRES_USER", ""),
				Password: getEnv("POSTGRES_PASSWORD", ""),
				SslMode:  getEnv("POSTGRES_SSLMODE", ""),
			},
			Redis: RedisConfig{
				Host:     getEnv("REDIS_HOST", "localhost"),
				Port:     getEnv("REDIS_PORT", "6379"),
				Password: getEnv("REDIS_PASSWORD", ""),
				DB:       getEnvInt("REDIS_DB", 0),
			},
			Jwt: Jwt{
				SecretKey: getEnv("JWT_SECRET_KEY", ""),
			},
			ApiKey: ApiKey{
				Key: getEnv("API_KEY", ""),
			},
		}

		log.Println("Configuration loaded successfully")
	})

	return &cfg
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// Address returns the server address in format host:port.
func (c *BlokConfig) Address() string {
	return net.JoinHostPort("", c.Server.Port)
}

func (c *BlokConfig) SrvConfig() ServerConfig {
	return c.Server
}

// DbConfig returns the postgresql configuration.
func (c *BlokConfig) DBConfig() PostgresConfig {
	return c.Postgres
}

// GenerateDSN returns a psql url.
func (p *PostgresConfig) GenerateDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		p.User, p.Password, p.Host, p.Port, p.DBName,
	)
}
