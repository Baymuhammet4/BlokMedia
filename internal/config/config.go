package config

import (
	"fmt"
	"log"
	"net"
	"os"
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
	Jwt      Jwt
	ApiKey   ApiKey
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
