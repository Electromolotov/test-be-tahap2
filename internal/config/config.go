package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr string

	DBDriver string
	DBDSN    string

	JWTSecret          string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	TransferPollEvery  time.Duration
	TransferBatchSize  int
}

func MustLoad() Config {
	cfg := Config{
		HTTPAddr:          getenv("HTTP_ADDR", ":8080"),
		DBDriver:          getenv("DB_DRIVER", "postgres"),
		DBDSN:             getenv("DB_DSN", "postgres://postgres:@dahparah@db:5432/wallet_db?sslmode=disable"),
		JWTSecret:         getenv("JWT_SECRET", "dev-secret-change-me"),
		AccessTokenTTL:    mustDuration(getenv("ACCESS_TOKEN_TTL", "15m")),
		RefreshTokenTTL:   mustDuration(getenv("REFRESH_TOKEN_TTL", "168h")),
		TransferPollEvery: mustDuration(getenv("TRANSFER_POLL_EVERY", "2s")),
		TransferBatchSize: mustInt(getenv("TRANSFER_BATCH_SIZE", "20")),
	}

	if cfg.JWTSecret == "dev-secret-change-me" {
		log.Println("WARNING: using default JWT_SECRET; set it for production")
	}
	return cfg
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func mustDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		log.Fatalf("invalid duration %q: %v", s, err)
	}
	return d
}

func mustInt(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		log.Fatalf("invalid int %q: %v", s, err)
	}
	return i
}
