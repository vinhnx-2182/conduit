package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// NotImplemented giữ chỗ cho route chưa làm.
func NotImplemented(c *echo.Context) error {
	// Trả thẳng JSON: ErrorHandler coi mọi lỗi từ 500 trở lên là lỗi nội bộ.
	return c.JSON(http.StatusNotImplemented, map[string]any{"errors": map[string][]string{"body": {"not implemented"}}})
}
