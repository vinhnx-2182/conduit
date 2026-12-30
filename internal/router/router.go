// Package router khai báo middleware và route.
package router

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/vinhnx-2182/conduit/internal/handlers"
)

func New(
	tags *handlers.TagHandler,
	articles *handlers.ArticleHandler,
	comments *handlers.CommentHandler,
	profiles *handlers.ProfileHandler,
) *echo.Echo {
	e := echo.New()
	e.Validator = handlers.NewValidator()
	e.HTTPErrorHandler = handlers.ErrorHandler
	// Pre chạy trước khi Echo tìm route, nên mới bỏ được dấu / ở cuối.
	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(middleware.RequestID(), middleware.RequestLogger(), middleware.Recover(), middleware.CORS("*"))

	api := e.Group("/api")
	api.GET("/ping", handlers.Ping)
	api.POST("/users", handlers.NotImplemented)
	api.POST("/users/login", handlers.NotImplemented)
	api.GET("/tags", tags.List)
	api.GET("/articles", articles.List)
	api.GET("/articles/:slug", articles.Get)
	api.POST("/articles", articles.Create)
	api.PUT("/articles/:slug", articles.Update)
	api.DELETE("/articles/:slug", articles.Delete)
	api.GET("/articles/:slug/comments", comments.List)
	api.POST("/articles/:slug/comments", comments.Create)
	api.GET("/profiles/:username", profiles.Get)

	return e
}
