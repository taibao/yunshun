// Package model 定义认证模块使用的数据库实体与传输对象。
//
// 实体按当前表结构映射；随着 adminuser / student 模块落地，
// 对应实体将迁往各自模块，auth 通过其 Service 读取，避免长期跨模块直连表。
package model

import (
	"time"

	"gorm.io/gorm"
)

// Student 对应 student 表。
type Student struct {
	ID           uint64         `gorm:"column:id;primaryKey"`
	Phone        string         `gorm:"column:phone"`
	PasswordHash string         `gorm:"column:password_hash"`
	Nickname     string         `gorm:"column:nickname"`
	Gender       *string        `gorm:"column:gender"`
	AvatarURL    *string        `gorm:"column:avatar_url"`
	Email        *string        `gorm:"column:email"`
	Status       string         `gorm:"column:status"`
	LastLoginAt  *time.Time     `gorm:"column:last_login_at"`
	CreatedAt    time.Time      `gorm:"column:created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at"`
}

// TableName 指定表名。
func (Student) TableName() string { return "student" }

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
