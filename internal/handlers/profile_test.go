package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestProfileHandlerGet(t *testing.T) {
	tests := []struct {
		name       string
		username   string
		wantStatus int
		wantBody   string
	}{
		{"có user", "jake", http.StatusOK, `{"profile":` + jakeJSON + `}`},
		{"không có user", "nobody", http.StatusNotFound, `{"errors":{"profile":["not found"]}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.HTTPErrorHandler = ErrorHandler
			e.GET("/api/profiles/:username", NewProfileHandler(sampleUsers).Get)
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/profiles/"+tt.username, nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, muốn %d", rec.Code, tt.wantStatus)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, muốn %s", got, tt.wantBody)
			}
		})
	}
}
