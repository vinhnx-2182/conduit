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

// UserFinder là phần của repository mà ProfileHandler và CommentHandler cần.
type UserFinder interface {
	FindByUsername(ctx context.Context, username string) (models.User, error)
}

type ProfileHandler struct {
	users UserFinder
}

func NewProfileHandler(users UserFinder) *ProfileHandler {
	return &ProfileHandler{users: users}
}

// Get xử lý GET /api/profiles/:username.
func (h *ProfileHandler) Get(c *echo.Context) error {
	user, err := h.users.FindByUsername(c.Request().Context(), c.Param("username"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &NotFoundError{Resource: "profile"}
	}
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, presenter.Profile(user))
}
