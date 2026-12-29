package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// Ping xử lý GET /api/ping.
func Ping(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
}
