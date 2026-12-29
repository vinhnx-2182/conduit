// Package config đọc cấu hình từ biến môi trường.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr              string
	DatabaseURL       string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
}

// Load trả cấu hình; giá trị mặc định khớp với container conduit-db ở máy local.
func Load() (Config, error) {
	cfg := Config{
		Addr:        getenv("ADDR", ":8080"),
		DatabaseURL: getenv("DATABASE_URL", "postgres://conduit:secret@localhost:5432/conduit?sslmode=disable"),
	}
	var err error
	if cfg.DBMaxOpenConns, err = strconv.Atoi(getenv("DB_MAX_OPEN_CONNS", "10")); err != nil {
		return cfg, fmt.Errorf("DB_MAX_OPEN_CONNS: %w", err)
	}
	if cfg.DBMaxIdleConns, err = strconv.Atoi(getenv("DB_MAX_IDLE_CONNS", "5")); err != nil {
		return cfg, fmt.Errorf("DB_MAX_IDLE_CONNS: %w", err)
	}
	if cfg.DBConnMaxLifetime, err = time.ParseDuration(getenv("DB_CONN_MAX_LIFETIME", "30m")); err != nil {
		return cfg, fmt.Errorf("DB_CONN_MAX_LIFETIME: %w", err)
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
