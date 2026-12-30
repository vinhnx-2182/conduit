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

// headerDebugUser chứa username của người gọi. Tạm dùng tới khi có JWT ở Bài 4: ai cũng giả mạo được.
const headerDebugUser = "X-Debug-User"

// ArticleFinder là phần của ArticleStore mà CommentHandler cần.
type ArticleFinder interface {
	FindBySlug(ctx context.Context, slug string) (models.Article, error)
}

// CommentStore là phần của repository mà CommentHandler cần.
type CommentStore interface {
	ListByArticle(ctx context.Context, articleID uint) ([]models.Comment, error)
	Create(ctx context.Context, comment *models.Comment) error
}

type CommentHandler struct {
	comments CommentStore
	articles ArticleFinder
	users    UserFinder
}

func NewCommentHandler(comments CommentStore, articles ArticleFinder, users UserFinder) *CommentHandler {
	return &CommentHandler{comments: comments, articles: articles, users: users}
}

type createCommentRequest struct {
	Comment struct {
		Body string `json:"body" validate:"required"`
	} `json:"comment"`
}

// List xử lý GET /api/articles/:slug/comments.
func (h *CommentHandler) List(c *echo.Context) error {
	article, err := findArticle(c, h.articles)
	if err != nil {
		return err
	}
	comments, err := h.comments.ListByArticle(c.Request().Context(), article.ID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, presenter.Comments(comments))
}

// Create xử lý POST /api/articles/:slug/comments.
func (h *CommentHandler) Create(c *echo.Context) error {
	author, err := h.debugUser(c)
	if err != nil {
		return err
	}
	article, err := findArticle(c, h.articles)
	if err != nil {
		return err
	}

	var req createCommentRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	comment := models.Comment{Body: req.Comment.Body, ArticleID: article.ID, AuthorID: author.ID, Author: author}
	if err := h.comments.Create(c.Request().Context(), &comment); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, presenter.Comment(comment))
}

// debugUser lấy người gọi từ header X-Debug-User.
func (h *CommentHandler) debugUser(c *echo.Context) (models.User, error) {
	username := c.Request().Header.Get(headerDebugUser)
	if username == "" {
		return models.User{}, &UnauthorizedError{Reason: "is missing"}
	}
	user, err := h.users.FindByUsername(c.Request().Context(), username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user, &UnauthorizedError{Reason: "is invalid"}
	}
	return user, err
}
