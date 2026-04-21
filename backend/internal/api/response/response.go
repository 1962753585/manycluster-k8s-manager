package response

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/lixin/k8s-manyclustermanager/backend/internal/persistence/repositories"
)

type Meta struct {
	RequestID string    `json:"requestId,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message,omitempty"`
}

type Envelope struct {
	Data any  `json:"data,omitempty"`
	Meta Meta `json:"meta"`
}

type ErrorBody struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
	Meta  Meta      `json:"meta"`
}

type AppError struct {
	Status  int
	Code    string
	Message string
	Details any
}

func (e *AppError) Error() string {
	return e.Message
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Envelope{Data: data, Meta: meta(c, "")})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Envelope{Data: data, Meta: meta(c, "")})
}

func JSON(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{Data: data, Meta: meta(c, "")})
}

func JSONMessage(c *gin.Context, status int, data any, message string) {
	c.JSON(status, Envelope{Data: data, Meta: meta(c, message)})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func Abort(c *gin.Context, err error) {
	appErr := normalize(err)
	Fail(c, appErr.Status, appErr.Code, appErr.Message, asMap(appErr.Details))
}

func Fail(c *gin.Context, status int, code, message string, details map[string]any) {
	c.AbortWithStatusJSON(status, ErrorEnvelope{
		Error: ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
		Meta: meta(c, ""),
	})
}

func normalize(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	if errors.Is(err, repositories.ErrNotFound) {
		return &AppError{
			Status:  http.StatusNotFound,
			Code:    "not_found",
			Message: "resource not found",
		}
	}
	return &AppError{
		Status:  http.StatusInternalServerError,
		Code:    "internal_error",
		Message: err.Error(),
	}
}

func meta(c *gin.Context, message string) Meta {
	requestID, _ := c.Get("requestID")
	id, _ := requestID.(string)
	return Meta{
		RequestID: id,
		Timestamp: time.Now().UTC(),
		Message:   message,
	}
}

func asMap(value any) map[string]any {
	if value == nil {
		return nil
	}
	if existing, ok := value.(map[string]any); ok {
		return existing
	}
	return map[string]any{"detail": value}
}
