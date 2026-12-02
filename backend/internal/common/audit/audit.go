// Package audit 定义操作日志的写入与读取契约，供各业务模块解耦使用。
package audit

import (
	"context"
	"strconv"

	"github.com/gin-gonic/gin"

	"yunshu/backend/internal/common/ctxkeys"
)

// Entry 是一条待写入的审计日志。
type Entry struct {
	AdminUserID  uint64
	OperatorName string
	Module       string
	Action       string
	Target       string
	Detail       any
	IP           string
	UserAgent    string
}

// Recorder 写入审计日志；实现方为 oplog 模块。
type Recorder interface {
	Record(ctx context.Context, entry Entry) error
}

// LogItem 是对外暴露的日志项；detail/userAgent 仅在详情中返回。
type LogItem struct {
	ID           string  `json:"id"`
	AdminUserID  *string `json:"adminUserId"`
	OperatorName string  `json:"operatorName"`
	Module       *string `json:"module"`
	Action       string  `json:"action"`
	Target       *string `json:"target"`
	Detail       any     `json:"detail,omitempty"`
	IP           *string `json:"ip"`
	UserAgent    *string `json:"userAgent,omitempty"`
	CreatedAt    string  `json:"createdAt"`
}

// LogReader 按操作人读取最近日志。
type LogReader interface {
	ListByAdminUser(ctx context.Context, adminUserID uint64, limit int) ([]LogItem, error)
}

// FromGin 从当前请求上下文构造日志条目。
func FromGin(c *gin.Context, module, action, target string, detail any) Entry {
	var adminUserID uint64
	if raw := c.GetString(ctxkeys.UserID); raw != "" {
		adminUserID, _ = strconv.ParseUint(raw, 10, 64)
	}
	return Entry{
		AdminUserID:  adminUserID,
		OperatorName: c.GetString(ctxkeys.OperatorName),
		Module:       module,
		Action:       action,
		Target:       target,
		Detail:       detail,
		IP:           c.ClientIP(),
		UserAgent:    c.Request.UserAgent(),
	}
}
