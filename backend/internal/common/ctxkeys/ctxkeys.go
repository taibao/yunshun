// Package ctxkeys 定义 gin.Context 中使用的公共键，避免包之间循环依赖。
package ctxkeys

const (
	// TraceID 请求追踪 ID。
	TraceID = "traceId"
	// UserID 当前登录用户 ID（字符串）。
	UserID = "auth.userId"
	// Realm 当前认证域：student / admin。
	Realm = "auth.realm"
	// Claims 当前令牌声明（*jwt.Claims）。
	Claims = "auth.claims"
	// Permissions 当前后台用户权限码集合（[]string）。
	Permissions = "auth.permissions"
	// IsSuper 是否超级管理员（bool）。
	IsSuper = "auth.isSuper"
	// OperatorName 当前后台用户名，用于操作日志快照。
	OperatorName = "auth.operatorName"
)
