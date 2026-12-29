package handlers

import (
	"context"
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
	Create(ctx context.Context, article *models.Article, tagNames []string) error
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
	article, err := h.find(c)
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
	if err := h.articles.Create(ctx, &article, req.Article.TagList); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, presenter.Article(article))
}

// Update xử lý PUT /api/articles/:slug.
func (h *ArticleHandler) Update(c *echo.Context) error {
	current, err := h.find(c)
	if err != nil {
		return err
	}

	// Bind đè lên bài hiện có: field không gửi lên thì giữ nguyên.
	var req struct {
		Article struct {
			models.Article
			TagList *[]string `json:"tagList"`
		} `json:"article"`
	}
	req.Article.Article = current
	if err := c.Bind(&req); err != nil {
		return err
	}
	article := req.Article.Article

	ctx := c.Request().Context()
	if article.Title != current.Title {
		if article.Slug, err = h.newSlug(ctx, article.Title, article.ID); err != nil {
			return err
		}
	}
	if err := h.articles.Save(ctx, &article, req.Article.TagList); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, presenter.Article(article))
}

// Delete xử lý DELETE /api/articles/:slug.
func (h *ArticleHandler) Delete(c *echo.Context) error {
	article, err := h.find(c)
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

// find lấy bài theo slug trên path.
func (h *ArticleHandler) find(c *echo.Context) (models.Article, error) {
	article, err := h.articles.FindBySlug(c.Request().Context(), c.Param("slug"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return article, &NotFoundError{Resource: "article"}
	}
	return article, err
}
