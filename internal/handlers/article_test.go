package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"

	"github.com/vinhnx-2182/conduit/internal/models"
)

// fakeArticleStore giữ bài viết trong slice, thay cho DB khi test handler.
type fakeArticleStore struct {
	articles []models.Article
}

func (f *fakeArticleStore) List(context.Context) ([]models.Article, error) {
	return f.articles, nil
}

func (f *fakeArticleStore) FindBySlug(_ context.Context, slug string) (models.Article, error) {
	for _, a := range f.articles {
		if a.Slug == slug {
			return a, nil
		}
	}
	return models.Article{}, gorm.ErrRecordNotFound
}

func sampleArticle() models.Article {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return models.Article{
		Model: gorm.Model{ID: 1, CreatedAt: at, UpdatedAt: at},
		Slug:  "a", Title: "A", Description: "d", Body: "b",
		Tags: []models.Tag{{ID: 1, Name: "go"}},
	}
}

func serve(t *testing.T, store *fakeArticleStore, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	e := echo.New()
	h := NewArticleHandler(store)
	e.GET("/api/articles", h.List)
	e.GET("/api/articles/:slug", h.Get)

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestArticleHandlerRead(t *testing.T) {
	const summary = `"slug":"a","title":"A","description":"d","tagList":["go"],` +
		`"createdAt":"2026-01-02T03:04:05Z","updatedAt":"2026-01-02T03:04:05Z"`

	tests := []struct {
		name       string
		articles   []models.Article
		path       string
		wantStatus int
		wantBody   string
	}{
		{"danh sách rỗng", nil, "/api/articles", http.StatusOK, `{"articles":[],"articlesCount":0}`},
		{"danh sách không có body", []models.Article{sampleArticle()}, "/api/articles", http.StatusOK,
			`{"articles":[{` + summary + `}],"articlesCount":1}`},
		{"chi tiết có body", []models.Article{sampleArticle()}, "/api/articles/a", http.StatusOK,
			`{"article":{` + summary + `,"body":"b"}}`},
		{"slug không tồn tại", nil, "/api/articles/x", http.StatusNotFound, `{"message":"Not Found"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, &fakeArticleStore{articles: tt.articles}, http.MethodGet, tt.path, "")

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, muốn %d", rec.Code, tt.wantStatus)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, muốn %s", got, tt.wantBody)
			}
		})
	}
}
