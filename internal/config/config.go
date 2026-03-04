package config

import (
	"fmt"
	"os"
)

type Config struct {
	DB DBConfig
}

type DBConfig struct {
	Host     string
	User     string
	Password string
	Name     string
	Port     string
	SSLMode  string
}

func Load() Config {
	return Config{
		DB: DBConfig{
			Host:     envOrDefault("DB_HOST", "localhost"),
			User:     envOrDefault("DB_USER", "andriipuziuk"),
			Password: envOrDefault("DB_PASSWORD", "postgres"),
			Name:     envOrDefault("DB_NAME", "postgres"),
			Port:     envOrDefault("DB_PORT", "5432"),
			SSLMode:  envOrDefault("DB_SSLMODE", "disable"),
		},
	}
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		c.Host,
		c.User,
		c.Password,
		c.Name,
		c.Port,
		c.SSLMode,
	)
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
