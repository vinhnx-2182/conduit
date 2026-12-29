package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"

	"github.com/vinhnx-2182/conduit/internal/models"
	"github.com/vinhnx-2182/conduit/internal/presenter"
)

// ArticleStore là phần của repository mà ArticleHandler cần.
type ArticleStore interface {
	List(ctx context.Context) ([]models.Article, error)
	FindBySlug(ctx context.Context, slug string) (models.Article, error)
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

// find lấy bài theo slug trên path.
func (h *ArticleHandler) find(c *echo.Context) (models.Article, error) {
	article, err := h.articles.FindBySlug(c.Request().Context(), c.Param("slug"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return article, echo.ErrNotFound
	}
	return article, err
}
