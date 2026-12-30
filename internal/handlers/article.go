package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gosimple/slug"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"

	"github.com/vinhnx-2182/conduit/internal/models"
	"github.com/vinhnx-2182/conduit/internal/presenter"
)

// ArticleStore là phần của repository mà ArticleHandler cần.
type ArticleStore interface {
	List(ctx context.Context) ([]models.Article, error)
	FindBySlug(ctx context.Context, slug string) (models.Article, error)
	UniqueSlug(ctx context.Context, base string, excludeID uint) (string, error)
	CreateWithTags(ctx context.Context, article *models.Article, tagNames []string) error
	Save(ctx context.Context, article *models.Article, tagNames *[]string) error
	Delete(ctx context.Context, article *models.Article) error
}

type ArticleHandler struct {
	articles ArticleStore
}

func NewArticleHandler(articles ArticleStore) *ArticleHandler {
	return &ArticleHandler{articles: articles}
}

// List xử lý GET /api/articles.
func (h *ArticleHandler) List(c *echo.Context) error {
	articles, err := h.articles.List(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, presenter.Articles(articles))
}

// Get xử lý GET /api/articles/:slug.
func (h *ArticleHandler) Get(c *echo.Context) error {
	c.Logger().Info("xem bài viết", "slug", c.Param("slug"))
	article, err := findArticle(c, h.articles)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, presenter.Article(article))
}

type createArticleRequest struct {
	Article struct {
		Title       string   `json:"title" validate:"required"`
		Description string   `json:"description" validate:"required"`
		Body        string   `json:"body" validate:"required"`
		TagList     []string `json:"tagList"`
	} `json:"article"`
}

// updateArticleRequest chỉ khai báo field client được sửa; id, slug, author gửi lên bị bỏ qua.
// Con trỏ nil nghĩa là field không được gửi.
type updateArticleRequest struct {
	Article struct {
		Title       *string         `json:"title" validate:"omitnil,min=1"`
		Description *string         `json:"description" validate:"omitnil,min=1"`
		Body        *string         `json:"body" validate:"omitnil,min=1"`
		TagList     json.RawMessage `json:"tagList"` // giữ thô để phân biệt không gửi với null
	} `json:"article"`
}

// Create xử lý POST /api/articles.
func (h *ArticleHandler) Create(c *echo.Context) error {
	var req createArticleRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	ctx := c.Request().Context()
	slug, err := h.newSlug(ctx, req.Article.Title, 0)
	if err != nil {
		return err
	}
	article := models.Article{
		Slug:        slug,
		Title:       req.Article.Title,
		Description: req.Article.Description,
		Body:        req.Article.Body,
	}
	if err := h.articles.CreateWithTags(ctx, &article, req.Article.TagList); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, presenter.Article(article))
}

// Update xử lý PUT /api/articles/:slug.
func (h *ArticleHandler) Update(c *echo.Context) error {
	// Bài cần sửa chỉ xác định bằng slug trên path.
	article, err := findArticle(c, h.articles)
	if err != nil {
		return err
	}

	var req updateArticleRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}
	tagNames, err := parseTagList(req.Article.TagList)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	if title := req.Article.Title; title != nil && *title != article.Title {
		article.Title = *title
		if article.Slug, err = h.newSlug(ctx, *title, article.ID); err != nil {
			return err
		}
	}
	if req.Article.Description != nil {
		article.Description = *req.Article.Description
	}
	if req.Article.Body != nil {
		article.Body = *req.Article.Body
	}
	if err := h.articles.Save(ctx, &article, tagNames); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, presenter.Article(article))
}

// parseTagList trả nil khi không gửi tagList; [] là xoá hết tag, null là không hợp lệ.
func parseTagList(raw json.RawMessage) (*[]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var names []string
	if err := json.Unmarshal(raw, &names); err != nil {
		return nil, echo.ErrBadRequest
	}
	if names == nil {
		return nil, &ValidationError{Fields: map[string][]string{"tagList": {"can't be blank"}}}
	}
	return &names, nil
}

// Delete xử lý DELETE /api/articles/:slug.
func (h *ArticleHandler) Delete(c *echo.Context) error {
	article, err := findArticle(c, h.articles)
	if err != nil {
		return err
	}
	if err := h.articles.Delete(c.Request().Context(), &article); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *ArticleHandler) newSlug(ctx context.Context, title string, excludeID uint) (string, error) {
	base := slug.Make(title)
	if base == "" {
		base = "article"
	}
	return h.articles.UniqueSlug(ctx, base, excludeID)
}

// findArticle lấy bài theo slug trên path.
func findArticle(c *echo.Context, articles ArticleFinder) (models.Article, error) {
	article, err := articles.FindBySlug(c.Request().Context(), c.Param("slug"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return article, &NotFoundError{Resource: "article"}
	}
	return article, err
}
