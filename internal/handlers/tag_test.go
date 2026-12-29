package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

type fakeTagLister struct {
	names []string
	err   error
}

func (f fakeTagLister) ListNames(context.Context) ([]string, error) {
	return f.names, f.err
}

func TestTagHandlerList(t *testing.T) {
	tests := []struct {
		name       string
		lister     fakeTagLister
		wantStatus int
		wantBody   string
	}{
		{"có tag", fakeTagLister{names: []string{"echo", "go"}}, http.StatusOK, `{"tags":["echo","go"]}`},
		{"không có tag", fakeTagLister{names: []string{}}, http.StatusOK, `{"tags":[]}`},
		{"repository trả nil", fakeTagLister{}, http.StatusOK, `{"tags":[]}`},
		{"lỗi truy vấn", fakeTagLister{err: errors.New("db down")}, http.StatusInternalServerError, `{"errors":{"body":["internal error"]}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.HTTPErrorHandler = ErrorHandler
			e.GET("/api/tags", NewTagHandler(tt.lister).List)
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/tags", nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, muốn %d", rec.Code, tt.wantStatus)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, muốn %s", got, tt.wantBody)
			}
		})
	}
}
