package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"yunshu/backend/internal/common/ctxkeys"
)

// AccessLog 记录访问日志。
func AccessLog(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		if raw := c.Request.URL.RawQuery; raw != "" {
			path += "?" + raw
		}

		c.Next()

		attrs := []any{
			"method", c.Request.Method,
			"path", path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
			"ip", c.ClientIP(),
		}
		if v, ok := c.Get(ctxkeys.TraceID); ok {
			attrs = append(attrs, "trace_id", v)
		}
		if v, ok := c.Get(ctxkeys.UserID); ok {
			attrs = append(attrs, "user_id", v)
		}
		if len(c.Errors) > 0 {
			attrs = append(attrs, "errors", c.Errors.String())
		}

		if c.Writer.Status() >= 500 {
			log.Error("request", attrs...)
		} else {
			log.Info("request", attrs...)
		}
	}
}
