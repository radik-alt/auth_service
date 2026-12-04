package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	GRPCAddr    string
	DB          string
	LogLevel    string
	MetricsAddr string
	S3Conf      S3Config
}

func Load(path string) (*AppConfig, error) {
	_ = godotenv.Load(path)

	cfg := &AppConfig{
		GRPCAddr:    envOr("GRPC_ADDR", ":50051"),
		DB:          os.Getenv("DATABASE_URL"),
		LogLevel:    envOr("LOG_LEVEL", "info"),
		MetricsAddr: envOr("METRICS_ADDR", ":9090"),
		S3Conf: S3Config{
			Endpoint:       envOr("S3_ENDPOINT", ""),
			AccessKey:      envOr("S3_ACCESS_KEY", ""),
			SecretKey:      envOr("S3_SECRET_KEY", ""),
			PublicEndpoint: envOr("S3_PUBLIC_ENDPOINT", ""),
			Bucket:         envOr("S3_BUCKET", ""),
		},
	}

	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func validateConfig(cfg *AppConfig) error {
	if cfg.DB == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	if cfg.S3Conf.Endpoint == "" {
		return fmt.Errorf("S3_ENDPOINT is required")
	}

	if cfg.S3Conf.AccessKey == "" {
		return fmt.Errorf("S3_ACCESS_KEY is required")
	}

	if cfg.S3Conf.SecretKey == "" {
		return fmt.Errorf("S3_SECRET_KEY is required")
	}

	if cfg.S3Conf.PublicEndpoint == "" {
		return fmt.Errorf("S3_PUBLIC_ENDPOINT is required")
	}

	if cfg.S3Conf.Bucket == "" {
		return fmt.Errorf("S3_BUCKET is required")
	}

	return nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
