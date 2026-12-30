package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/vinhnx-2182/conduit/internal/models"
)

type ArticleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) withRelations(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Preload("Author").Preload("Tags", func(db *gorm.DB) *gorm.DB {
		return db.Order("tags.id")
	})
}

// List trả tất cả bài viết, mới nhất trước. Lọc và phân trang làm ở Bài 5.
func (r *ArticleRepository) List(ctx context.Context) ([]models.Article, error) {
	var articles []models.Article
	err := r.withRelations(ctx).Order("created_at DESC, id DESC").Find(&articles).Error
	return articles, err
}

// FindBySlug trả gorm.ErrRecordNotFound khi không có bài.
func (r *ArticleRepository) FindBySlug(ctx context.Context, slug string) (models.Article, error) {
	var article models.Article
	err := r.withRelations(ctx).Where("slug = ?", slug).First(&article).Error
	return article, err
}

// UniqueSlug trả base, hoặc base kèm hậu tố số nếu bài khác đã dùng.
func (r *ArticleRepository) UniqueSlug(ctx context.Context, base string, excludeID uint) (string, error) {
	slug := base
	for i := 2; ; i++ {
		var count int64
		err := r.db.WithContext(ctx).Model(&models.Article{}).
			Where("slug = ? AND id <> ?", slug, excludeID).Count(&count).Error
		if err != nil || count == 0 {
			return slug, err
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
}

// CreateWithTags lưu bài mới cùng các tag, tạo tag chưa có. Tất cả nằm trong một transaction:
// lưu bài lỗi thì tag vừa tạo cũng bị huỷ.
func (r *ArticleRepository) CreateWithTags(ctx context.Context, article *models.Article, tagNames []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tags, err := findOrCreateTags(tx, tagNames)
		if err != nil {
			return err
		}
		article.Tags = tags
		// Tag đã có đủ ID, chỉ cần ghi article_tags.
		return tx.Omit("Tags.*").Create(article).Error
	})
}

// Save ghi lại bài viết; tagNames là nil thì giữ nguyên tag.
func (r *ArticleRepository) Save(ctx context.Context, article *models.Article, tagNames *[]string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Author", "Tags").Save(article).Error; err != nil {
			return err
		}
		if tagNames == nil {
			return nil
		}
		tags, err := findOrCreateTags(tx, *tagNames)
		if err != nil {
			return err
		}
		if err := tx.Model(article).Association("Tags").Replace(tags); err != nil {
			return err
		}
		article.Tags = tags
		return nil
	})
}

func (r *ArticleRepository) Delete(ctx context.Context, article *models.Article) error {
	return r.db.WithContext(ctx).Delete(article).Error
}

func findOrCreateTags(tx *gorm.DB, names []string) ([]models.Tag, error) {
	tags := make([]models.Tag, 0, len(names))
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true

		var tag models.Tag
		if err := tx.Where(models.Tag{Name: name}).FirstOrCreate(&tag).Error; err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, nil
}
