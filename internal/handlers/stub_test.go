package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestNotImplemented(t *testing.T) {
	e := echo.New()
	e.POST("/api/users", NotImplemented)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/users", nil))

	if rec.Code != http.StatusNotImplemented {
		t.Errorf("status = %d, muốn 501", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"errors":{"body":["not implemented"]}}` {
		t.Errorf("body = %s", got)
	}
}
