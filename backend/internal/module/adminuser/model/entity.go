// Package model 定义后台用户、角色与权限的实体和传输对象。
//
// adminuser 模块是 admin_user / admin_role / permission 的归属模块；
// 认证模块为登录查询保留了同结构实体，后续可改为依赖本模块 Service。
package model

import (
	"time"

	"gorm.io/gorm"
)

// AdminUser 对应 admin_user 表。
type AdminUser struct {
	ID           uint64         `gorm:"column:id;primaryKey"`
	Username     string         `gorm:"column:username"`
	PasswordHash string         `gorm:"column:password_hash"`
	Phone        *string        `gorm:"column:phone"`
	Email        *string        `gorm:"column:email"`
	Department   *string        `gorm:"column:department"`
	AdminRoleID  uint64         `gorm:"column:admin_role_id"`
	Status       string         `gorm:"column:status"`
	LastLoginAt  *time.Time     `gorm:"column:last_login_at"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at"`
}

// TableName 指定表名。
func (AdminUser) TableName() string { return "admin_user" }

// AdminRole 对应 admin_role 表。
type AdminRole struct {
	ID          uint64         `gorm:"column:id;primaryKey"`
	Name        string         `gorm:"column:name"`
	Code        string         `gorm:"column:code"`
	Description *string        `gorm:"column:description"`
	IsSuper     bool           `gorm:"column:is_super"`
	IsBuiltin   bool           `gorm:"column:is_builtin"`
	CreatedAt   time.Time      `gorm:"column:created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at"`
}

// TableName 指定表名。
func (AdminRole) TableName() string { return "admin_role" }

// Permission 对应 permission 表。
type Permission struct {
	ID        uint64    `gorm:"column:id;primaryKey"`
	Code      string    `gorm:"column:code"`
	GroupKey  string    `gorm:"column:group_key"`
	GroupName string    `gorm:"column:group_name"`
	Name      string    `gorm:"column:name"`
	Sort      int       `gorm:"column:sort"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// TableName 指定表名。
func (Permission) TableName() string { return "permission" }

// UserRow 是带角色名的用户查询结果。
type UserRow struct {
	AdminUser
	RoleName string `gorm:"column:role_name"`
}
