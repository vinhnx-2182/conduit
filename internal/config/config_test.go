package config

import (
	"testing"
	"time"
)

func TestLoadPool(t *testing.T) {
	tests := []struct {
		name                 string
		open, idle, lifetime string
		wantOpen, wantIdle   int
		wantLifetime         time.Duration
		wantErr              bool
	}{
		{name: "mặc định", wantOpen: 10, wantIdle: 5, wantLifetime: 30 * time.Minute},
		{name: "đọc từ biến môi trường", open: "20", idle: "2", lifetime: "1h",
			wantOpen: 20, wantIdle: 2, wantLifetime: time.Hour},
		{name: "số không hợp lệ", open: "nhiều", wantErr: true},
		{name: "thời lượng không hợp lệ", lifetime: "30", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DB_MAX_OPEN_CONNS", tt.open)
			t.Setenv("DB_MAX_IDLE_CONNS", tt.idle)
			t.Setenv("DB_CONN_MAX_LIFETIME", tt.lifetime)

			cfg, err := Load()

			if tt.wantErr {
				if err == nil {
					t.Fatal("muốn có lỗi")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.DBMaxOpenConns != tt.wantOpen || cfg.DBMaxIdleConns != tt.wantIdle || cfg.DBConnMaxLifetime != tt.wantLifetime {
				t.Errorf("pool = %d/%d/%s", cfg.DBMaxOpenConns, cfg.DBMaxIdleConns, cfg.DBConnMaxLifetime)
			}
		})
	}
}
