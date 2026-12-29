// Lệnh seed thêm vài bài viết mẫu; chạy nhiều lần không tạo trùng.
package main

import (
	"log/slog"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/vinhnx-2182/conduit/internal/config"
	"github.com/vinhnx-2182/conduit/internal/models"
)

func main() {
	if err := run(); err != nil {
		slog.Error("seed thất bại", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{IgnoreRelationshipsWhenMigrating: true})
	if err != nil {
		return err
	}
	if err := db.AutoMigrate(&models.Article{}, &models.ArticleTag{}); err != nil {
		return err
	}

	samples := []struct {
		slug, title string
		tags        []string
	}{
		{"hoc-go-co-ban", "Học Go cơ bản", []string{"go"}},
		{"lam-quen-echo", "Làm quen Echo", []string{"go", "echo"}},
		{"truy-van-voi-gorm", "Truy vấn với GORM", []string{"go", "gorm"}},
	}

	// Cách nhau một phút để thứ tự "mới nhất trước" rõ ràng.
	base := time.Now().Add(-time.Hour)
	for i, s := range samples {
		tags := make([]models.Tag, len(s.tags))
		for j, name := range s.tags {
			if err := db.Where(models.Tag{Name: name}).FirstOrCreate(&tags[j]).Error; err != nil {
				return err
			}
		}
		article := models.Article{
			Model: gorm.Model{CreatedAt: base.Add(time.Duration(i) * time.Minute)},
			Slug:  s.slug, Title: s.title, Description: "Bài mẫu", Body: "Nội dung " + s.title, Tags: tags,
		}
		if err := db.Where("slug = ?", s.slug).FirstOrCreate(&article).Error; err != nil {
			return err
		}
	}
	slog.Info("seed xong", "articles", len(samples))
	return nil
}
