// Lệnh seed thêm user, bài viết, tag và comment mẫu; chạy nhiều lần không tạo trùng.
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
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return err
	}
	if err := db.AutoMigrate(&models.User{}, &models.Tag{}, &models.Article{}, &models.Comment{}); err != nil {
		return err
	}

	// Password chưa phải hash bcrypt nên các user này không đăng nhập được ở Bài 4.
	users := []models.User{
		{Username: "jake", Email: "jake@example.com", Password: "chua-hash", Bio: "Viết về Go"},
		{Username: "anna", Email: "anna@example.com", Password: "chua-hash"},
	}
	for i := range users {
		if err := db.Where("username = ?", users[i].Username).FirstOrCreate(&users[i]).Error; err != nil {
			return err
		}
	}
	jake, anna := users[0], users[1]

	type comment struct {
		author models.User
		body   string
	}
	samples := []struct {
		slug, title string
		author      models.User
		tags        []string
		comments    []comment
	}{
		{"hoc-go-co-ban", "Học Go cơ bản", jake, []string{"go"}, []comment{{anna, "Bài dễ hiểu"}, {jake, "Cảm ơn bạn"}}},
		{"lam-quen-echo", "Làm quen Echo", jake, []string{"go", "echo"}, []comment{{anna, "Chờ bài tiếp theo"}}},
		{"truy-van-voi-gorm", "Truy vấn với GORM", anna, []string{"go", "gorm"}, nil},
	}

	// Cách nhau một phút để thứ tự "mới nhất trước" rõ ràng.
	base := time.Now().Add(-time.Hour)
	tagLinks, comments := 0, 0
	for i, s := range samples {
		tags := make([]models.Tag, len(s.tags))
		for j, name := range s.tags {
			if err := db.Where(models.Tag{Name: name}).FirstOrCreate(&tags[j]).Error; err != nil {
				return err
			}
		}
		article := models.Article{
			Model: gorm.Model{CreatedAt: base.Add(time.Duration(i) * time.Minute)},
			Slug:  s.slug, Title: s.title, Description: "Bài mẫu", Body: "Nội dung " + s.title,
			AuthorID: &s.author.ID, Tags: tags,
		}
		if err := db.Where("slug = ?", s.slug).FirstOrCreate(&article).Error; err != nil {
			return err
		}
		// Bài mẫu seed từ Bài 2 chưa có tác giả.
		if article.AuthorID == nil {
			if err := db.Model(&article).Update("author_id", s.author.ID).Error; err != nil {
				return err
			}
		}
		for j, sc := range s.comments {
			c := models.Comment{
				Model: gorm.Model{CreatedAt: base.Add(time.Duration(i+j+1) * time.Minute)},
				Body:  sc.body, ArticleID: article.ID, AuthorID: sc.author.ID,
			}
			err := db.Where("article_id = ? AND author_id = ? AND body = ?", c.ArticleID, c.AuthorID, c.Body).
				FirstOrCreate(&c).Error
			if err != nil {
				return err
			}
		}
		tagLinks += len(s.tags)
		comments += len(s.comments)
	}
	slog.Info("seed xong", "users", len(users), "articles", len(samples), "article_tags", tagLinks, "comments", comments)
	return nil
}
