// Package repository chứa các truy vấn GORM.
package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/vinhnx-2182/conduit/internal/models"
)

type TagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) *TagRepository {
	return &TagRepository{db: db}
}

// ListNames trả tên tất cả tag theo thứ tự bảng chữ cái; không có tag thì trả slice rỗng.
func (r *TagRepository) ListNames(ctx context.Context) ([]string, error) {
	names := []string{}
	err := r.db.WithContext(ctx).Model(&models.Tag{}).Order("name").Pluck("name", &names).Error
	return names, err
}
