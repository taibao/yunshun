// Package repository 提供后台用户、角色与权限的数据访问。
package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"yunshu/backend/internal/module/adminuser/model"
)

// UserFilter 是用户列表筛选条件。
type UserFilter struct {
	Keyword  string
	RoleID   uint64
	Status   string
	Page     int
	PageSize int
}

// Repository 是后台账号相关表的访问层。
type Repository struct {
	db *gorm.DB
}

// New 构造仓储。
func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// ListUsers 分页查询用户，并带出角色名。
func (r *Repository) ListUsers(ctx context.Context, f UserFilter) ([]model.UserRow, int64, error) {
	base := r.userQuery(ctx, f)

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []model.UserRow
	err := base.Select("admin_user.*, admin_role.name AS role_name").
		Order("admin_user.created_at DESC, admin_user.id DESC").
		Offset((f.Page - 1) * f.PageSize).
		Limit(f.PageSize).
		Scan(&rows).Error
	return rows, total, err
}

// GetUserRow 查询单个用户（含角色名）。
func (r *Repository) GetUserRow(ctx context.Context, id uint64) (*model.UserRow, error) {
	var row model.UserRow
	err := r.db.WithContext(ctx).
		Table("admin_user").
		Select("admin_user.*, admin_role.name AS role_name").
		Joins("LEFT JOIN admin_role ON admin_role.id = admin_user.admin_role_id").
		Where("admin_user.id = ? AND admin_user.deleted_at IS NULL", id).
		Take(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UsernameExists 判断用户名是否被占用（含逻辑删除记录，P3）。
func (r *Repository) UsernameExists(ctx context.Context, username string, excludeID uint64) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).Unscoped().Model(&model.AdminUser{}).Where("username = ?", username)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// PhoneExists 判断手机号是否被占用（含逻辑删除记录）。
func (r *Repository) PhoneExists(ctx context.Context, phone string, excludeID uint64) (bool, error) {
	if phone == "" {
		return false, nil
	}
	var count int64
	query := r.db.WithContext(ctx).Unscoped().Model(&model.AdminUser{}).Where("phone = ?", phone)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateUser 新增用户。
func (r *Repository) CreateUser(ctx context.Context, user *model.AdminUser) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// UpdateUser 按字段更新用户。
func (r *Repository) UpdateUser(ctx context.Context, id uint64, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.AdminUser{}).Where("id = ?", id).Updates(fields).Error
}

// UpdateUserStatus 启用/禁用。
func (r *Repository) UpdateUserStatus(ctx context.Context, id uint64, status string) error {
	return r.db.WithContext(ctx).Model(&model.AdminUser{}).Where("id = ?", id).UpdateColumn("status", status).Error
}

// UpdateUserPassword 更新密码哈希。
func (r *Repository) UpdateUserPassword(ctx context.Context, id uint64, hash string) error {
	return r.db.WithContext(ctx).Model(&model.AdminUser{}).Where("id = ?", id).UpdateColumn("password_hash", hash).Error
}

// SoftDeleteUser 逻辑删除用户。
func (r *Repository) SoftDeleteUser(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.AdminUser{}, id).Error
}

// ListRoles 查询全部未删除角色。
func (r *Repository) ListRoles(ctx context.Context) ([]model.AdminRole, error) {
	var roles []model.AdminRole
	err := r.db.WithContext(ctx).Order("is_super DESC, id ASC").Find(&roles).Error
	return roles, err
}

// GetRole 查询单个角色。
func (r *Repository) GetRole(ctx context.Context, id uint64) (*model.AdminRole, error) {
	var role model.AdminRole
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// RoleCodeExists 判断角色编码是否占用（含逻辑删除记录）。
func (r *Repository) RoleCodeExists(ctx context.Context, code string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Unscoped().Model(&model.AdminRole{}).Where("code = ?", code).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateRole 新增角色。
func (r *Repository) CreateRole(ctx context.Context, role *model.AdminRole) error {
	return r.db.WithContext(ctx).Create(role).Error
}

// UpdateRole 编辑角色名称与描述。
func (r *Repository) UpdateRole(ctx context.Context, id uint64, name string, description *string) error {
	return r.db.WithContext(ctx).Model(&model.AdminRole{}).Where("id = ?", id).
		Updates(map[string]any{"name": name, "description": description}).Error
}

// SoftDeleteRole 逻辑删除角色。
func (r *Repository) SoftDeleteRole(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.AdminRole{}, id).Error
}

// CountUsersByRole 统计角色下的未删除用户数。
func (r *Repository) CountUsersByRole(ctx context.Context, roleID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.AdminUser{}).Where("admin_role_id = ?", roleID).Count(&count).Error
	return count, err
}

// CountUsersByRoles 批量统计各角色用户数。
func (r *Repository) CountUsersByRoles(ctx context.Context, roleIDs []uint64) (map[uint64]int64, error) {
	result := make(map[uint64]int64, len(roleIDs))
	if len(roleIDs) == 0 {
		return result, nil
	}
	var rows []struct {
		AdminRoleID uint64 `gorm:"column:admin_role_id"`
		Count       int64  `gorm:"column:cnt"`
	}
	err := r.db.WithContext(ctx).
		Model(&model.AdminUser{}).
		Select("admin_role_id, COUNT(*) AS cnt").
		Where("admin_role_id IN ?", roleIDs).
		Group("admin_role_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.AdminRoleID] = row.Count
	}
	return result, nil
}

// PermissionIDsByRoles 批量查询角色权限 ID。
func (r *Repository) PermissionIDsByRoles(ctx context.Context, roleIDs []uint64) (map[uint64][]uint64, error) {
	result := make(map[uint64][]uint64, len(roleIDs))
	if len(roleIDs) == 0 {
		return result, nil
	}
	var rows []struct {
		AdminRoleID  uint64 `gorm:"column:admin_role_id"`
		PermissionID uint64 `gorm:"column:permission_id"`
	}
	err := r.db.WithContext(ctx).
		Table("admin_role_permission").
		Select("admin_role_id, permission_id").
		Where("admin_role_id IN ?", roleIDs).
		Order("permission_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.AdminRoleID] = append(result[row.AdminRoleID], row.PermissionID)
	}
	return result, nil
}

// AllPermissions 查询全部权限项。
func (r *Repository) AllPermissions(ctx context.Context) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.WithContext(ctx).Order("id").Find(&permissions).Error
	return permissions, err
}

// PermissionsByIDs 查询指定权限项。
func (r *Repository) PermissionsByIDs(ctx context.Context, ids []uint64) ([]model.Permission, error) {
	if len(ids) == 0 {
		return []model.Permission{}, nil
	}
	var permissions []model.Permission
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&permissions).Error
	return permissions, err
}

// ReplaceRolePermissions 全量替换角色权限。
func (r *Repository) ReplaceRolePermissions(ctx context.Context, roleID uint64, permissionIDs []uint64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM admin_role_permission WHERE admin_role_id = ?", roleID).Error; err != nil {
			return err
		}
		for _, permissionID := range permissionIDs {
			if err := tx.Exec(
				"INSERT INTO admin_role_permission (admin_role_id, permission_id) VALUES (?, ?)",
				roleID, permissionID,
			).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// RoleOptions 查询角色下拉项。
func (r *Repository) RoleOptions(ctx context.Context) ([]model.AdminRole, error) {
	var roles []model.AdminRole
	err := r.db.WithContext(ctx).
		Select("id, name, code").
		Order("is_super DESC, id ASC").
		Find(&roles).Error
	return roles, err
}

// IsNotFound 判断记录不存在。
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

func (r *Repository) userQuery(ctx context.Context, f UserFilter) *gorm.DB {
	query := r.db.WithContext(ctx).
		Table("admin_user").
		Joins("LEFT JOIN admin_role ON admin_role.id = admin_user.admin_role_id").
		Where("admin_user.deleted_at IS NULL")

	if f.Keyword != "" {
		like := "%" + f.Keyword + "%"
		query = query.Where("(admin_user.username LIKE ? OR admin_user.phone LIKE ?)", like, like)
	}
	if f.RoleID > 0 {
		query = query.Where("admin_user.admin_role_id = ?", f.RoleID)
	}
	if f.Status != "" {
		query = query.Where("admin_user.status = ?", f.Status)
	}
	return query
}
