// Lệnh api chạy HTTP server của Conduit.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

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
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

	// Bảng users và tags đã có từ golang-migrate thì AutoMigrate giữ nguyên; bảng article_tags
	// và các khoá ngoại được tạo theo quan hệ khai báo trong model.
	if err := db.AutoMigrate(&models.User{}, &models.Tag{}, &models.Article{}, &models.Comment{}); err != nil {
		return err
	}

	// Tạm thời: bật log SQL sau AutoMigrate để chỉ đếm câu SQL của request.
	if os.Getenv("LOG_SQL") != "" {
		db.Logger = logger.Default.LogMode(logger.Info)
	}

	articles := repository.NewArticleRepository(db)
	users := repository.NewUserRepository(db)
	e := router.New(
		handlers.NewTagHandler(repository.NewTagRepository(db)),
		handlers.NewArticleHandler(articles),
		handlers.NewCommentHandler(repository.NewCommentRepository(db), articles, users),
		handlers.NewProfileHandler(users),
	)
	for _, r := range e.Router().Routes() {
		e.Logger.Info("route", "method", r.Method, "path", r.Path)
	}
	// ctx bị huỷ khi nhận Ctrl+C hoặc SIGTERM; Start chờ request đang chạy rồi mới return.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	start := echo.StartConfig{Address: cfg.Addr, GracefulTimeout: 10 * time.Second}
	if err := start.Start(ctx, e); err != nil {
		return err
	}
	if err := sqlDB.Close(); err != nil {
		return err
	}
	e.Logger.Info("đã đóng kết nối DB, thoát")
	return nil
}
