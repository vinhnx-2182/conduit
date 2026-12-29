// Lệnh api chạy HTTP server của Conduit.
package main

import (
	"log/slog"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/vinhnx-2182/conduit/internal/config"
	"github.com/vinhnx-2182/conduit/internal/handlers"
	"github.com/vinhnx-2182/conduit/internal/models"
	"github.com/vinhnx-2182/conduit/internal/repository"
	"github.com/vinhnx-2182/conduit/internal/router"
)

func main() {
	if err := run(); err != nil {
		slog.Error("không khởi động được server", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return err
	}
	if err := db.AutoMigrate(&models.User{}, &models.Article{}, &models.Comment{}, &models.Tag{}); err != nil {
		return err
	}

	e := router.New(
		handlers.NewTagHandler(repository.NewTagRepository(db)),
		handlers.NewArticleHandler(repository.NewArticleRepository(db)),
	)
	for _, r := range e.Router().Routes() {
		e.Logger.Info("route", "method", r.Method, "path", r.Path)
	}
	return e.Start(cfg.Addr)
}
