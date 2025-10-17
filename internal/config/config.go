package config

import (
	// "fmt"
	"os"
)

type Config struct {
	Server   Serverconfig
	Database Databaseconfig
}

type Serverconfig struct {
	Port string
	Host string
}

type Databaseconfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

func Load() (*Config, error) {
	config := &Config{
		Server: Serverconfig{
			Host: getEnv("PORT", "8080"),
			Port: getEnv("HOST", "localhost"),
		},
		Database: Databaseconfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSsWORD", "password"),
			DBName:   getEnv("DB_NAME", "products_db"),
		},
	}
	return config, nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue

	}
	return value
}
