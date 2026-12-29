package models

import "gorm.io/gorm"

type Article struct {
	gorm.Model
	// Chỉ ràng buộc unique với bài chưa xoá, để slug của bài đã xoá mềm dùng lại được.
	Slug        string `gorm:"uniqueIndex:,where:deleted_at IS NULL;not null"`
	Title       string `gorm:"not null"`
	Description string `gorm:"not null"`
	Body        string `gorm:"not null"`
	Tags        []Tag  `gorm:"many2many:article_tags"`
}
