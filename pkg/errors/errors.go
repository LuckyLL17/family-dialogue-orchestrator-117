package errors

import (
	"encoding/json"
	stderrors "errors"
	"net/http"
)

type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func (e AppError) Error() string { return e.Code + ": " + e.Message }
func Invalid(message string) error {
	return AppError{Code: "invalid_input", Message: message, Status: http.StatusBadRequest}
}
func NotFound(message string) error {
	return AppError{Code: "not_found", Message: message, Status: http.StatusNotFound}
}
func Conflict(message string) error {
	return AppError{Code: "conflict", Message: message, Status: http.StatusConflict}
}
func Forbidden(message string) error {
	return AppError{Code: "forbidden", Message: message, Status: http.StatusForbidden}
}
func Normalize(err error) (int, map[string]any) {
	var app AppError
	if stderrors.As(err, &app) {
		return app.Status, map[string]any{"error": app}
	}
	return http.StatusInternalServerError, map[string]any{"error": AppError{Code: "internal_error", Message: "服务暂时不可用", Status: 500}}
}
func JSON(v any) []byte { data, _ := json.Marshal(v); return data }
