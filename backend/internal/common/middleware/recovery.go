package middleware

import (
	"log/slog"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
)

// Recovery 捕获 panic，记录堆栈并返回统一内部错误。
func Recovery(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error("panic recovered",
					"panic", rec,
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
					"stack", string(debug.Stack()),
				)
				response.Fail(c, errs.ErrInternal)
			}
		}()
		c.Next()
	}
}
