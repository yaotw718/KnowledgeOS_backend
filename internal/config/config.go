package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// 少于 32 字节的 HS256 密钥抵御不住离线爆破，启动时直接拒绝。
const minJWTSecretLength = 32

type Config struct {
	AppEnv          string
	AppVersion      string
	HTTPPort        string
	MySQLDSN        string
	JWTSecret       string
	JWTTTL          time.Duration
	ShutdownTimeout time.Duration
}

func Load() Config {
	_ = godotenv.Load()

	// 解析失败时留零值，由 Validate 统一报错，避免配置错误被静默兜底成默认值。
	jwtTTL, _ := time.ParseDuration(getEnv("JWT_TTL", "168h"))

	return Config{
		AppEnv:          getEnv("APP_ENV", "local"),
		AppVersion:      getEnv("APP_VERSION", "0.1.0"),
		HTTPPort:        getEnv("HTTP_PORT", "8080"),
		MySQLDSN:        os.Getenv("MYSQL_DSN"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		JWTTTL:          jwtTTL,
		ShutdownTimeout: 10 * time.Second,
	}
}

func (c Config) Validate() error {
	if len(c.JWTSecret) < minJWTSecretLength {
		return fmt.Errorf("JWT_SECRET must be at least %d characters, got %d", minJWTSecretLength, len(c.JWTSecret))
	}

	if c.JWTTTL <= 0 {
		return errors.New("JWT_TTL must be a positive duration such as 168h")
	}

	return nil
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
