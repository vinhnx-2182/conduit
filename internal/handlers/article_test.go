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

func (f *fakeArticleStore) UniqueSlug(_ context.Context, base string, _ uint) (string, error) {
	return base, nil
}

func (f *fakeArticleStore) CreateWithTags(_ context.Context, a *models.Article, names []string) error {
	a.ID = uint(len(f.articles) + 1)
	for _, n := range names {
		a.Tags = append(a.Tags, models.Tag{Name: n})
	}
	f.articles = append(f.articles, *a)
	return nil
}

func (f *fakeArticleStore) Save(_ context.Context, a *models.Article, _ *[]string) error {
	for i := range f.articles {
		if f.articles[i].ID == a.ID {
			f.articles[i] = *a
		}
	}
	return nil
}

func (f *fakeArticleStore) Delete(_ context.Context, a *models.Article) error {
	for i := range f.articles {
		if f.articles[i].ID == a.ID {
			f.articles = append(f.articles[:i], f.articles[i+1:]...)
			break
		}
	}
	return nil
}

func sampleArticle() models.Article {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return models.Article{
		Model: gorm.Model{ID: 1, CreatedAt: at, UpdatedAt: at},
		Slug:  "a", Title: "A", Description: "d", Body: "b",
		Tags:   []models.Tag{{ID: 1, Name: "go"}},
		Author: &models.User{Username: "jake", Email: "jake@example.com", Password: "bi-mat", Bio: "Viết về Go"},
	}
}

func serve(t *testing.T, store *fakeArticleStore, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	e := echo.New()
	e.Validator = NewValidator()
	e.HTTPErrorHandler = ErrorHandler
	h := NewArticleHandler(store)
	e.GET("/api/articles", h.List)
	e.GET("/api/articles/:slug", h.Get)
	e.POST("/api/articles", h.Create)
	e.PUT("/api/articles/:slug", h.Update)
	e.DELETE("/api/articles/:slug", h.Delete)

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestArticleHandlerRead(t *testing.T) {
	const summary = `"slug":"a","title":"A","description":"d","tagList":["go"],` +
		`"createdAt":"2026-01-02T03:04:05Z","updatedAt":"2026-01-02T03:04:05Z",` +
		`"favorited":false,"favoritesCount":0,` +
		`"author":{"username":"jake","bio":"Viết về Go","image":null,"following":false}`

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
		{"slug không tồn tại", nil, "/api/articles/x", http.StatusNotFound, `{"errors":{"article":["not found"]}}`},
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

func TestArticleHandlerWrite(t *testing.T) {
	tests := []struct {
		name         string
		method, path string
		body         string
		wantStatus   int
		wantContains []string
	}{
		{"tạo bài", http.MethodPost, "/api/articles",
			`{"article":{"title":"How to train your dragon","description":"d","body":"b","tagList":["go"]}}`,
			http.StatusCreated, []string{`"slug":"how-to-train-your-dragon"`, `"tagList":["go"]`, `"author":null`}},
		{"JSON sai cú pháp", http.MethodPost, "/api/articles", `{"article":`, http.StatusBadRequest, nil},
		{"chỉ đổi body", http.MethodPut, "/api/articles/a", `{"article":{"body":"mới"}}`,
			http.StatusOK, []string{`"slug":"a"`, `"title":"A"`, `"body":"mới"`}},
		{"đổi title thì đổi slug", http.MethodPut, "/api/articles/a", `{"article":{"title":"Tên mới"}}`,
			http.StatusOK, []string{`"slug":"ten-moi"`, `"body":"b"`}},
		{"bỏ qua id và slug trong body", http.MethodPut, "/api/articles/a", `{"article":{"slug":"b","id":999,"body":"mới"}}`,
			http.StatusOK, []string{`"slug":"a"`, `"body":"mới"`}},
		{"title rỗng khi sửa", http.MethodPut, "/api/articles/a", `{"article":{"title":""}}`,
			http.StatusUnprocessableEntity, []string{`"title":["can't be blank"]`}},
		{"tagList null", http.MethodPut, "/api/articles/a", `{"article":{"tagList":null}}`,
			http.StatusUnprocessableEntity, []string{`"tagList":["can't be blank"]`}},
		{"sửa bài không tồn tại", http.MethodPut, "/api/articles/x", `{"article":{}}`, http.StatusNotFound, nil},
		{"xoá bài", http.MethodDelete, "/api/articles/a", "", http.StatusNoContent, nil},
		{"xoá bài không tồn tại", http.MethodDelete, "/api/articles/x", "", http.StatusNotFound, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeArticleStore{articles: []models.Article{sampleArticle()}}

			rec := serve(t, store, tt.method, tt.path, tt.body)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, muốn %d, body = %s", rec.Code, tt.wantStatus, rec.Body)
			}
			for _, want := range tt.wantContains {
				if !strings.Contains(rec.Body.String(), want) {
					t.Errorf("body = %s, thiếu %s", rec.Body, want)
				}
			}
		})
	}
}

func TestArticleHandlerErrors(t *testing.T) {
	tests := []struct {
		name         string
		method, path string
		body         string
		wantStatus   int
		wantBody     string
	}{
		{"thiếu title và body", http.MethodPost, "/api/articles", `{"article":{"description":"d"}}`,
			http.StatusUnprocessableEntity, `{"errors":{"body":["can't be blank"],"title":["can't be blank"]}}`},
		{"title rỗng", http.MethodPost, "/api/articles", `{"article":{"title":"","description":"d","body":"b"}}`,
			http.StatusUnprocessableEntity, `{"errors":{"title":["can't be blank"]}}`},
		{"JSON sai cú pháp", http.MethodPost, "/api/articles", `{"article":`,
			http.StatusBadRequest, `{"errors":{"body":["bad request"]}}`},
		{"route không tồn tại", http.MethodGet, "/api/khong-co", "",
			http.StatusNotFound, `{"errors":{"body":["not found"]}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, &fakeArticleStore{}, tt.method, tt.path, tt.body)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, muốn %d", rec.Code, tt.wantStatus)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, muốn %s", got, tt.wantBody)
			}
		})
	}
}
