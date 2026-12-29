// Package handlers nhận request và trả JSON.
package handlers

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"
)

// TagLister là phần của repository mà TagHandler cần, tách ra để test không cần DB.
type TagLister interface {
	ListNames(ctx context.Context) ([]string, error)
}

type TagHandler struct {
	tags TagLister
}

func NewTagHandler(tags TagLister) *TagHandler {
	return &TagHandler{tags: tags}
}

// List xử lý GET /api/tags.
func (h *TagHandler) List(c *echo.Context) error {
	names, err := h.tags.ListNames(c.Request().Context())
	if err != nil {
		return err
	}
	// Đặc tả yêu cầu danh sách rỗng là [], không phải null.
	if names == nil {
		names = []string{}
	}
	return c.JSON(http.StatusOK, map[string][]string{"tags": names})
}
