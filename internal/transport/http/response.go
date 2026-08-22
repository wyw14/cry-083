package http

import (
	"errors"
	stdhttp "net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/wyw14/cry-083/internal/middleware"
	"github.com/wyw14/cry-083/internal/platform/idempotency"
)

type errorBody struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields"`
	RequestID string            `json:"request_id"`
}

func respondError(c *gin.Context, status int, code, message string, fields map[string]string) {
	if fields == nil {
		fields = map[string]string{}
	}
	c.AbortWithStatusJSON(status, gin.H{"error": errorBody{Code: code, Message: message, Fields: fields, RequestID: middleware.CurrentRequestID(c)}})
}

func bindJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		fields := map[string]string{}
		var validation validator.ValidationErrors
		if errors.As(err, &validation) {
			for _, field := range validation {
				fields[strings.ToLower(field.Field())] = "failed " + field.Tag() + " validation"
			}
		}
		respondError(c, stdhttp.StatusBadRequest, "INVALID_REQUEST", "request body is invalid", fields)
		return false
	}
	return true
}

func mapError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		respondError(c, 404, "NOT_FOUND", "resource was not found", nil)
	case errors.Is(err, idempotency.ErrConflict):
		respondError(c, 409, "IDEMPOTENCY_CONFLICT", err.Error(), nil)
	case strings.Contains(err.Error(), "version conflict"):
		respondError(c, 409, "VERSION_CONFLICT", err.Error(), nil)
	case strings.Contains(err.Error(), "not found"):
		respondError(c, 404, "NOT_FOUND", err.Error(), nil)
	default:
		respondError(c, 422, "BUSINESS_RULE_VIOLATION", err.Error(), nil)
	}
}
