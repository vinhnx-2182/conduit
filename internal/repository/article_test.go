package repository

import (
	"context"
	"os"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/vinhnx-2182/conduit/internal/models"
)

// openTestDB mở database trong TEST_DATABASE_URL; không đặt biến này thì bỏ qua test.
func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("cần TEST_DATABASE_URL")
	}
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if err := db.AutoMigrate(&models.User{}, &models.Tag{}, &models.Article{}, &models.Comment{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func count(t *testing.T, db *gorm.DB, table string) int64 {
	t.Helper()
	var n int64
	if err := db.Table(table).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCreateWithTagsRollback(t *testing.T) {
	db := openTestDB(t)
	repo := NewArticleRepository(db)
	ctx := context.Background()

	first := models.Article{Slug: "test-trung-slug", Title: "T", Description: "d", Body: "b"}
	if err := repo.CreateWithTags(ctx, &first, []string{"test-tag-cu"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM article_tags WHERE article_id = ?", first.ID)
		db.Unscoped().Delete(&first)
		db.Where("name = ?", "test-tag-cu").Delete(&models.Tag{})
	})

	tables := []string{"articles", "tags", "article_tags"}
	before := map[string]int64{}
	for _, table := range tables {
		before[table] = count(t, db, table)
	}

	// Tag mới được tạo trước, sau đó lưu bài lỗi vì trùng slug.
	second := models.Article{Slug: first.Slug, Title: "T", Description: "d", Body: "b"}
	err := repo.CreateWithTags(ctx, &second, []string{"test-tag-cu", "test-tag-moi"})
	if err == nil || !strings.Contains(err.Error(), "idx_articles_slug") {
		t.Fatalf("lỗi = %v, muốn lỗi trùng idx_articles_slug", err)
	}
	t.Log("lỗi:", err)

	for _, table := range tables {
		after := count(t, db, table)
		t.Logf("%s: trước %d, sau %d", table, before[table], after)
		if after != before[table] {
			t.Errorf("%s đổi từ %d thành %d", table, before[table], after)
		}
	}
}
