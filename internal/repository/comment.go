package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/vinhnx-2182/conduit/internal/models"
)

type CommentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

// ListByArticle trả comment của bài kèm tác giả, mới nhất trước.
func (r *CommentRepository) ListByArticle(ctx context.Context, articleID uint) ([]models.Comment, error) {
	var comments []models.Comment
	err := r.db.WithContext(ctx).Preload("Author").Where("article_id = ?", articleID).
		Order("created_at DESC, id DESC").Find(&comments).Error
	return comments, err
}

func (r *CommentRepository) Create(ctx context.Context, comment *models.Comment) error {
	return r.db.WithContext(ctx).Omit("Author").Create(comment).Error
}
