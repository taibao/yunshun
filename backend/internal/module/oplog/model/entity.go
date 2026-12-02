// Package model 定义操作日志实体与传输对象。
package model

import "time"

// OperationLog 对应 operation_log 表。
type OperationLog struct {
	ID           uint64    `gorm:"column:id;primaryKey"`
	AdminUserID  *uint64   `gorm:"column:admin_user_id"`
	OperatorName string    `gorm:"column:operator_name"`
	Module       *string   `gorm:"column:module"`
	Action       string    `gorm:"column:action"`
	Target       *string   `gorm:"column:target"`
	Detail       *string   `gorm:"column:detail"`
	IP           *string   `gorm:"column:ip"`
	UserAgent    *string   `gorm:"column:user_agent"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

// TableName 指定表名。
func (OperationLog) TableName() string { return "operation_log" }
