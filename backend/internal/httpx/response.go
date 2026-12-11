// Package httpx provides the shared JSON envelope and error helpers used by
// every HTTP handler.
package httpx

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// ErrorDetail is the machine-readable error payload.
type ErrorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
	Details any               `json:"details,omitempty"`
}

// ErrorBody is the single error envelope for the whole API.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// Error writes an error envelope and aborts the handler chain.
func Error(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
}

// ErrorWithDetails writes an error envelope with structured metadata.
func ErrorWithDetails(c *gin.Context, status int, code, message string, details any) {
	c.AbortWithStatusJSON(status, ErrorBody{Error: ErrorDetail{Code: code, Message: message, Details: details}})
}

// ValidationError writes a 422 with per-field messages.
func ValidationError(c *gin.Context, fields map[string]string) {
	c.AbortWithStatusJSON(422, ErrorBody{Error: ErrorDetail{
		Code:    "validation_error",
		Message: "请求数据校验失败",
		Fields:  fields,
	}})
}

// Page is a paginated list response.
type Page[T any] struct {
	Items  []T `json:"items"`
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// Limit returns the requested page size, clamped to [1, max].
func Limit(raw string, fallback, max int) int {
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return fallback
	}
	if n > max {
		return max
	}
	return n
}

// Offset returns the requested offset, or zero.
func Offset(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// FieldErrors is a small builder for validation maps.
func FieldErrors() map[string]string {
	return map[string]string{}
}
