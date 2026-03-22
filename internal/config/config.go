package config

import (
	"fmt"
	"log"
	"os"
)

type Config struct {
	AppPort string
	DSN     string // Data Source Name для подключения к PostgreSQL
}

func Load() *Config {
	cfg := &Config{
		AppPort: getEnv("APP_PORT", "8080"),
		DSN:     buildDSN(),
	}

	return cfg
}

func buildDSN() string {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "taskuser")
	password := getEnv("DB_PASSWORD", "taskpass")
	dbname := getEnv("DB_NAME", "taskdb")
	sslmode := getEnv("DB_SSLMODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode,
	)

	log.Printf("Connecting to DB: host=%s port=%s dbname=%s", host, port, dbname)

	return dsn
}

// getEnv возвращает значение переменной окружения или fallback по умолчанию
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
