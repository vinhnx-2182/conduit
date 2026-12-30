package handlers

import (
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

// ValidationError gom lỗi theo tên field trong JSON.
type ValidationError struct {
	Fields map[string][]string
}

func (e *ValidationError) Error() string { return "dữ liệu không hợp lệ" }

// NotFoundError báo tài nguyên không tồn tại; Resource là key trong body lỗi.
type NotFoundError struct {
	Resource string
}

func (e *NotFoundError) Error() string { return e.Resource + " not found" }

// UnauthorizedError báo không xác định được người gọi.
type UnauthorizedError struct {
	Reason string
}

func (e *UnauthorizedError) Error() string { return "token " + e.Reason }

// Validator gắn go-playground/validator vào e.Validator.
type Validator struct {
	validate *validator.Validate
}

func NewValidator() *Validator {
	v := validator.New(validator.WithRequiredStructEnabled())
	// Báo lỗi theo tên trong tag json thay vì tên field của Go.
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		return name
	})
	return &Validator{validate: v}
}

func (v *Validator) Validate(i any) error {
	err := v.validate.Struct(i)
	var fieldErrors validator.ValidationErrors
	if !errors.As(err, &fieldErrors) {
		return err
	}
	fields := map[string][]string{}
	for _, fe := range fieldErrors {
		// Các rule đang dùng (required, min=1) đều nghĩa là để trống.
		fields[fe.Field()] = []string{"can't be blank"}
	}
	return &ValidationError{Fields: fields}
}

// ErrorHandler trả mọi lỗi theo dạng {"errors":{"<key>":["..."]}}.
func ErrorHandler(c *echo.Context, err error) {
	if res, _ := echo.UnwrapResponse(c.Response()); res != nil && res.Committed {
		return
	}

	status := http.StatusInternalServerError
	fields := map[string][]string{"body": {"internal error"}}

	var invalid *ValidationError
	var notFound *NotFoundError
	var unauthorized *UnauthorizedError
	var coder echo.HTTPStatusCoder
	switch {
	case errors.As(err, &invalid):
		status, fields = http.StatusUnprocessableEntity, invalid.Fields
	case errors.As(err, &notFound):
		status, fields = http.StatusNotFound, map[string][]string{notFound.Resource: {"not found"}}
	case errors.As(err, &unauthorized):
		status, fields = http.StatusUnauthorized, map[string][]string{"token": {unauthorized.Reason}}
	case errors.As(err, &coder) && coder.StatusCode() < http.StatusInternalServerError:
		status = coder.StatusCode()
		fields = map[string][]string{"body": {strings.ToLower(http.StatusText(status))}}
	default:
		// Chi tiết chỉ ghi vào log, không trả cho client.
		c.Logger().Error("lỗi nội bộ", "error", err)
	}

	if err := c.JSON(status, map[string]any{"errors": fields}); err != nil {
		c.Logger().Error("không gửi được response lỗi", "error", err)
	}
}
