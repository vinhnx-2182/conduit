// Package presenter chuyển model sang cấu trúc JSON theo đặc tả RealWorld.
package presenter

import (
	"time"

	"github.com/vinhnx-2182/conduit/internal/models"
)

// ArticleSummary là một bài trong danh sách; đặc tả không trả body ở đây.
type ArticleSummary struct {
	Slug           string      `json:"slug"`
	Title          string      `json:"title"`
	Description    string      `json:"description"`
	TagList        []string    `json:"tagList"`
	CreatedAt      time.Time   `json:"createdAt"`
	UpdatedAt      time.Time   `json:"updatedAt"`
	Favorited      bool        `json:"favorited"`      // luôn false tới Bài 6
	FavoritesCount int         `json:"favoritesCount"` // luôn 0 tới Bài 6
	Author         *ProfileDTO `json:"author"`         // null khi bài chưa có tác giả (tới Bài 4)
}

type ArticleDTO struct {
	ArticleSummary
	Body string `json:"body"`
}

type SingleArticle struct {
	Article ArticleDTO `json:"article"`
}

type ArticleList struct {
	Articles      []ArticleSummary `json:"articles"`
	ArticlesCount int              `json:"articlesCount"`
}

func summary(a models.Article) ArticleSummary {
	tags := make([]string, 0, len(a.Tags))
	for _, t := range a.Tags {
		tags = append(tags, t.Name)
	}
	out := ArticleSummary{
		Slug:        a.Slug,
		Title:       a.Title,
		Description: a.Description,
		TagList:     tags,
		CreatedAt:   a.CreatedAt.UTC(),
		UpdatedAt:   a.UpdatedAt.UTC(),
	}
	if a.Author != nil {
		author := profile(*a.Author)
		out.Author = &author
	}
	return out
}

func Article(a models.Article) SingleArticle {
	return SingleArticle{Article: ArticleDTO{ArticleSummary: summary(a), Body: a.Body}}
}

func Articles(list []models.Article) ArticleList {
	out := make([]ArticleSummary, 0, len(list))
	for _, a := range list {
		out = append(out, summary(a))
	}
	return ArticleList{Articles: out, ArticlesCount: len(out)}
}
