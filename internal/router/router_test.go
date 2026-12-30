package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/vinhnx-2182/conduit/internal/handlers"
)

func TestMiddleware(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"route thường", "/api/ping", http.StatusOK},
		{"dấu / ở cuối", "/api/ping/", http.StatusOK},
		{"route lạ", "/api/khong-co", http.StatusNotFound},
	}

	e := New(handlers.NewTagHandler(nil), handlers.NewArticleHandler(nil),
		handlers.NewCommentHandler(nil, nil, nil), handlers.NewProfileHandler(nil))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.Header.Set(echo.HeaderOrigin, "http://frontend.test")
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, muốn %d", rec.Code, tt.wantStatus)
			}
			if rec.Header().Get(echo.HeaderXRequestID) == "" {
				t.Error("thiếu header X-Request-Id")
			}
			if got := rec.Header().Get(echo.HeaderAccessControlAllowOrigin); got != "*" {
				t.Errorf("Access-Control-Allow-Origin = %q, muốn *", got)
			}
		})
	}
}
