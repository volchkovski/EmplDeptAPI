package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPAddr string
	DSN      string
}

func Load() (Config, error) {
	port := getEnv("DB_PORT", "5432")
	host := getEnv("DB_HOST", "localhost")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "empldept")
	sslMode := getEnv("DB_SSLMODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbName, sslMode,
	)

	return Config{
		HTTPAddr: getEnv("HTTP_ADDR", ":8080"),
		DSN:      dsn,
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
