package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv          string
	AppVersion      string
	HTTPPort        string
	MySQLDSN        string
	ShutdownTimeout time.Duration
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		AppEnv:          getEnv("APP_ENV", "local"),
		AppVersion:      getEnv("APP_VERSION", "0.1.0"),
		HTTPPort:        getEnv("HTTP_PORT", "8080"),
		MySQLDSN:        os.Getenv("MYSQL_DSN"),
		ShutdownTimeout: 10 * time.Second,
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
