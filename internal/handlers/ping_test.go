package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestPing(t *testing.T) {
	e := echo.New()
	e.GET("/api/ping", Ping)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ping", nil))

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, muốn 200", rec.Code)
	}
	if got := rec.Header().Get(echo.HeaderContentType); got != echo.MIMEApplicationJSON {
		t.Errorf("Content-Type = %q, muốn %q", got, echo.MIMEApplicationJSON)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"message":"pong"}` {
		t.Errorf("body = %s", got)
	}
}
