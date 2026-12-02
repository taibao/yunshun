package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	"github.com/gin-gonic/gin"

	"yunshu/backend/internal/common/ctxkeys"
)

const headerRequestID = "X-Request-ID"

// RequestID 读取或生成请求追踪 ID，写入上下文与响应头。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := strings.TrimSpace(c.GetHeader(headerRequestID))
		if id == "" || len(id) > 64 {
			id = newTraceID()
		}
		c.Set(ctxkeys.TraceID, id)
		c.Writer.Header().Set(headerRequestID, id)
		c.Next()
	}
}

func newTraceID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "0000000000000000"
	}
	return hex.EncodeToString(b)
}
