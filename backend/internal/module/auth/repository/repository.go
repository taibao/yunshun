// Package repository 提供认证模块的数据访问。
package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"yunshu/backend/internal/module/auth/model"
)

// Repository 是认证相关表的 GORM 访问层。
type Repository struct {
	db *gorm.DB
}

// New 构造仓储。
func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// FindStudentByPhone 按手机号查询未删除学员；不存在返回 gorm.ErrRecordNotFound。
func (r *Repository) FindStudentByPhone(ctx context.Context, phone string) (*model.Student, error) {
	var student model.Student
	if err := r.db.WithContext(ctx).Where("phone = ?", phone).First(&student).Error; err != nil {
		return nil, err
	}
	return &student, nil
}

// FindStudentByID 按 ID 查询未删除学员。
func (r *Repository) FindStudentByID(ctx context.Context, id uint64) (*model.Student, error) {
	var student model.Student
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&student).Error; err != nil {
		return nil, err
	}
	return &student, nil
}

// FindAdminByUsername 按用户名查询未删除后台用户。
func (r *Repository) FindAdminByUsername(ctx context.Context, username string) (*model.AdminUser, error) {
	var user model.AdminUser
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// FindAdminByID 按 ID 查询未删除后台用户。
func (r *Repository) FindAdminByID(ctx context.Context, id uint64) (*model.AdminUser, error) {
	var user model.AdminUser
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// FindRoleByID 查询未删除角色。
func (r *Repository) FindRoleByID(ctx context.Context, id uint64) (*model.AdminRole, error) {
	var role model.AdminRole
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// PermissionCodes 返回角色权限码；超级管理员返回全部权限码。
func (r *Repository) PermissionCodes(ctx context.Context, role *model.AdminRole) ([]string, error) {
	codes := make([]string, 0, 33)

	if role.IsSuper {
		if err := r.db.WithContext(ctx).
			Model(&model.Permission{}).
			Order("id").
			Pluck("code", &codes).Error; err != nil {
			return nil, err
		}
		return codes, nil
	}

	if err := r.db.WithContext(ctx).
		Table("permission").
		Joins("JOIN admin_role_permission AS arp ON arp.permission_id = permission.id").
		Where("arp.admin_role_id = ?", role.ID).
		Order("permission.id").
		Pluck("permission.code", &codes).Error; err != nil {
		return nil, err
	}
	return codes, nil
}

// TouchStudentLogin 更新学员最后登录时间；失败不阻断登录。
func (r *Repository) TouchStudentLogin(ctx context.Context, id uint64, at time.Time) error {
	return r.db.WithContext(ctx).
		Model(&model.Student{}).
		Where("id = ?", id).
		UpdateColumn("last_login_at", at).Error
}

// TouchAdminLogin 更新后台用户最后登录时间；失败不阻断登录。
func (r *Repository) TouchAdminLogin(ctx context.Context, id uint64, at time.Time) error {
	return r.db.WithContext(ctx).
		Model(&model.AdminUser{}).
		Where("id = ?", id).
		UpdateColumn("last_login_at", at).Error
}

// IsNotFound 判断是否为记录不存在。
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
