package middleware

import (
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Logging(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		if logger == nil {
			return
		}

		fields := []zap.Field{
			zap.String("requestId", c.GetString("requestID")),
			zap.String("method", c.Request.Method),
			zap.String("route", routePattern(c)),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.Int("bytes", c.Writer.Size()),
			zap.String("clientIp", c.ClientIP()),
			zap.String("userAgent", c.Request.UserAgent()),
			zap.String("clusterId", firstValue(c.Param("clusterId"), c.GetHeader("X-MCM-Cluster"))),
			zap.String("namespace", firstValue(c.Param("namespace"), c.GetHeader("X-MCM-Namespace"))),
			zap.Bool("confirmed", c.GetHeader("X-MCM-Confirm") != "" || c.Query("confirm") == "true"),
			zap.Bool("mutating", isMutating(c.Request.Method)),
			zap.Strings("queryKeys", queryKeys(c)),
		}
		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("errors", c.Errors.String()))
		}

		switch {
		case c.Writer.Status() >= http.StatusInternalServerError:
			logger.Error("http audit", fields...)
		case c.Writer.Status() >= http.StatusBadRequest || isMutating(c.Request.Method):
			logger.Warn("http audit", fields...)
		default:
			logger.Info("http audit", fields...)
		}
	}
}

func routePattern(c *gin.Context) string {
	if fullPath := c.FullPath(); fullPath != "" {
		return fullPath
	}
	return c.Request.URL.Path
}

func isMutating(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func queryKeys(c *gin.Context) []string {
	keys := make([]string, 0, len(c.Request.URL.Query()))
	for key := range c.Request.URL.Query() {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func firstValue(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
