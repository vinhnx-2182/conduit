// Package config đọc cấu hình từ biến môi trường.
package config

import "os"

type Config struct {
	Addr        string
	DatabaseURL string
}

// Load trả cấu hình; giá trị mặc định khớp với container conduit-db ở máy local.
func Load() Config {
	return Config{
		Addr:        getenv("ADDR", ":8080"),
		DatabaseURL: getenv("DATABASE_URL", "postgres://conduit:secret@localhost:5432/conduit?sslmode=disable"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
