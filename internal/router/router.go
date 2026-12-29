// Package router khai báo middleware và route.
package router

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/vinhnx-2182/conduit/internal/handlers"
)

func New(tags *handlers.TagHandler, articles *handlers.ArticleHandler) *echo.Echo {
	e := echo.New()
	e.Validator = handlers.NewValidator()
	e.HTTPErrorHandler = handlers.ErrorHandler
	// Pre chạy trước khi Echo tìm route, nên mới bỏ được dấu / ở cuối.
	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(middleware.RequestID(), middleware.RequestLogger(), middleware.Recover(), middleware.CORS("*"))

	api := e.Group("/api")
	api.GET("/ping", handlers.Ping)
	api.GET("/panic", handlers.Panic) // route tạm
	api.GET("/sleep", handlers.Sleep) // route tạm
	api.POST("/users", handlers.NotImplemented)
	api.POST("/users/login", handlers.NotImplemented)
	api.GET("/tags", tags.List)
	api.GET("/articles", articles.List)
	api.GET("/articles/:slug", articles.Get)
	api.POST("/articles", articles.Create)
	api.PUT("/articles/:slug", articles.Update)
	api.DELETE("/articles/:slug", articles.Delete)

	return e
}
