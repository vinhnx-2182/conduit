package models

// ArticleTag là bảng trung gian Article–Tag, khai báo riêng để AutoMigrate tạo nó
// mà không kéo theo bảng tags (bảng này do golang-migrate quản lý).
type ArticleTag struct {
	ArticleID uint `gorm:"primaryKey"`
	TagID     uint `gorm:"primaryKey"`
}
