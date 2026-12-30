package models

import "gorm.io/gorm"

type Comment struct {
	gorm.Model
	Body      string `gorm:"not null"`
	ArticleID uint   `gorm:"index;not null"`
	AuthorID  uint   `gorm:"index;not null"`
	Author    User
}
