// Package router khai báo middleware và route.
package router

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/vinhnx-2182/conduit/internal/handlers"
)

func New(tags *handlers.TagHandler) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger(), middleware.Recover())

	api := e.Group("/api")
	api.GET("/tags", tags.List)

	return e
}
