package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

// Panic và Sleep là route tạm để thử Recover và graceful shutdown.

// Panic xử lý GET /api/panic.
func Panic(*echo.Context) error {
	panic("boom")
}

// Sleep xử lý GET /api/sleep, giả lập request chạy lâu.
func Sleep(c *echo.Context) error {
	c.Logger().Info("bắt đầu request chậm")
	time.Sleep(5 * time.Second)
	return c.JSON(http.StatusOK, map[string]string{"message": "xong"})
}
