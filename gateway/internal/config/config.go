package config

import (
	"os"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	HTTPAddr     string
	AuthGRPCAddr string
	UserGRPCAddr string
	LogLevel     string
}

func Load(path string) (*AppConfig, error) {
	_ = godotenv.Load(path)

	cfg := &AppConfig{
		HTTPAddr:     envOr("HTTP_ADDR", ":8080"),
		AuthGRPCAddr: envOr("AUTH_GRPC_ADDR", "localhost:50051"),
		UserGRPCAddr: envOr("USER_GRPC_ADDR", "localhost:50052"),
		LogLevel:     envOr("LOG_LEVEL", "info"),
	}

	return cfg, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
