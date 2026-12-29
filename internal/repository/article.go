package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/vinhnx-2182/conduit/internal/models"
)

type ArticleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) withTags(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Preload("Tags", func(db *gorm.DB) *gorm.DB {
		return db.Order("tags.id")
	})
}

// List trả tất cả bài viết, mới nhất trước. Lọc và phân trang làm ở Bài 5.
func (r *ArticleRepository) List(ctx context.Context) ([]models.Article, error) {
	var articles []models.Article
	err := r.withTags(ctx).Order("created_at DESC, id DESC").Find(&articles).Error
	return articles, err
}

// FindBySlug trả gorm.ErrRecordNotFound khi không có bài.
func (r *ArticleRepository) FindBySlug(ctx context.Context, slug string) (models.Article, error) {
	var article models.Article
	err := r.withTags(ctx).Where("slug = ?", slug).First(&article).Error
	return article, err
}
