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

type fakeUserFinder []models.User

func (f fakeUserFinder) FindByUsername(_ context.Context, username string) (models.User, error) {
	for _, u := range f {
		if u.Username == username {
			return u, nil
		}
	}
	return models.User{}, gorm.ErrRecordNotFound
}

type fakeCommentStore struct {
	comments []models.Comment
}

func (f *fakeCommentStore) ListByArticle(context.Context, uint) ([]models.Comment, error) {
	return f.comments, nil
}

func (f *fakeCommentStore) Create(_ context.Context, c *models.Comment) error {
	c.ID = uint(len(f.comments) + 1)
	f.comments = append(f.comments, *c)
	return nil
}

var sampleUsers = fakeUserFinder{
	{Model: gorm.Model{ID: 7}, Username: "jake", Email: "jake@example.com", Password: "bi-mat", Bio: "Viết về Go"},
}

const jakeJSON = `{"username":"jake","bio":"Viết về Go","image":null,"following":false}`

func TestCommentHandlerList(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	one := []models.Comment{{Model: gorm.Model{ID: 1, CreatedAt: at, UpdatedAt: at}, Body: "hay", Author: sampleUsers[0]}}

	tests := []struct {
		name       string
		comments   []models.Comment
		slug       string
		wantStatus int
		wantBody   string
	}{
		{"chưa có comment", nil, "a", http.StatusOK, `{"comments":[]}`},
		{"kèm author", one, "a", http.StatusOK,
			`{"comments":[{"id":1,"createdAt":"2026-01-02T03:04:05Z","updatedAt":"2026-01-02T03:04:05Z","body":"hay","author":` + jakeJSON + `}]}`},
		{"slug không tồn tại", one, "x", http.StatusNotFound, `{"errors":{"article":["not found"]}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveComments(&fakeCommentStore{comments: tt.comments}, http.MethodGet, tt.slug, "", "")

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, muốn %d", rec.Code, tt.wantStatus)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, muốn %s", got, tt.wantBody)
			}
		})
	}
}

func TestCommentHandlerCreate(t *testing.T) {
	const valid = `{"comment":{"body":"hay"}}`

	tests := []struct {
		name         string
		slug         string
		user         string
		body         string
		wantStatus   int
		wantContains string
		wantCreated  bool
	}{
		{"tạo comment", "a", "jake", valid, http.StatusCreated, `"body":"hay","author":` + jakeJSON, true},
		{"thiếu header", "x", "", valid, http.StatusUnauthorized, `{"errors":{"token":["is missing"]}}`, false},
		{"user không tồn tại", "a", "nobody", valid, http.StatusUnauthorized, `{"errors":{"token":["is invalid"]}}`, false},
		{"slug không tồn tại", "x", "jake", valid, http.StatusNotFound, `{"errors":{"article":["not found"]}}`, false},
		{"body rỗng", "a", "jake", `{"comment":{"body":""}}`, http.StatusUnprocessableEntity, `{"errors":{"body":["can't be blank"]}}`, false},
		{"JSON sai cú pháp", "a", "jake", `{"comment":`, http.StatusBadRequest, `{"errors":{"body":["bad request"]}}`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeCommentStore{}

			rec := serveComments(store, http.MethodPost, tt.slug, tt.user, tt.body)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, muốn %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tt.wantContains) {
				t.Errorf("body = %s, thiếu %s", rec.Body, tt.wantContains)
			}
			if created := len(store.comments) == 1; created != tt.wantCreated {
				t.Fatalf("đã tạo = %v, muốn %v", created, tt.wantCreated)
			}
			if tt.wantCreated && (store.comments[0].ArticleID != 1 || store.comments[0].AuthorID != 7) {
				t.Errorf("comment lưu sai khoá ngoại: %+v", store.comments[0])
			}
		})
	}
}

func serveComments(store *fakeCommentStore, method, slug, user, body string) *httptest.ResponseRecorder {
	e := echo.New()
	e.Validator = NewValidator()
	e.HTTPErrorHandler = ErrorHandler
	h := NewCommentHandler(store, &fakeArticleStore{articles: []models.Article{sampleArticle()}}, sampleUsers)
	e.GET("/api/articles/:slug/comments", h.List)
	e.POST("/api/articles/:slug/comments", h.Create)

	req := httptest.NewRequest(method, "/api/articles/"+slug+"/comments", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set("X-Debug-User", user)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}
