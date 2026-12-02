package model

import (
	"strconv"
	"time"
)

// AdminUserDTO 是后台用户响应对象。
type AdminUserDTO struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email"`
	Department  *string `json:"department"`
	RoleID      string  `json:"roleId"`
	RoleName    string  `json:"roleName"`
	Status      string  `json:"status"`
	LastLoginAt *string `json:"lastLoginAt"`
	CreatedAt   string  `json:"createdAt"`
}

// CreateUserRequest 新增后台用户。
type CreateUserRequest struct {
	Username   string  `json:"username" binding:"required,min=1,max=50"`
	Phone      string  `json:"phone" binding:"required,phone"`
	Email      *string `json:"email" binding:"omitempty,email,max=100"`
	Department *string `json:"department" binding:"omitempty,max=50"`
	RoleID     string  `json:"roleId" binding:"required"`
	Password   string  `json:"password" binding:"required,min=6,max=20"`
	Status     string  `json:"status" binding:"omitempty,oneof=active disabled"`
}

// UpdateUserRequest 编辑后台用户；密码留空不改，状态不可在此修改。
type UpdateUserRequest struct {
	Username   string  `json:"username" binding:"required,min=1,max=50"`
	Phone      string  `json:"phone" binding:"required,phone"`
	Email      *string `json:"email" binding:"omitempty,email,max=100"`
	Department *string `json:"department" binding:"omitempty,max=50"`
	RoleID     string  `json:"roleId" binding:"required"`
	Password   string  `json:"password" binding:"omitempty,min=6,max=20"`
}

// UpdateStatusRequest 启用/禁用。
type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=active disabled"`
}

// BatchUserRequest 批量操作。
type BatchUserRequest struct {
	IDs    []string `json:"ids" binding:"required,min=1,max=100"`
	Action string   `json:"action" binding:"required,oneof=enable disable delete"`
}

// FailedItem 批量操作失败项。
type FailedItem struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

// BatchResult 批量操作结果。
type BatchResult struct {
	SuccessCount int          `json:"successCount"`
	FailedItems  []FailedItem `json:"failedItems"`
}

// Role 是角色响应对象。
type Role struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Code           string   `json:"code"`
	Description    *string  `json:"description"`
	IsSuper        bool     `json:"isSuper"`
	IsBuiltin      bool     `json:"isBuiltin"`
	UserCount      int64    `json:"userCount"`
	PermissionIDs  []string `json:"permissionIds"`
	PermissionTags []string `json:"permissionTags"`
}

// CreateRoleRequest 新增角色。
type CreateRoleRequest struct {
	Name        string  `json:"name" binding:"required,min=1,max=50"`
	Code        string  `json:"code" binding:"required,max=50"`
	Description *string `json:"description" binding:"omitempty,max=255"`
}

// UpdateRoleRequest 编辑角色，编码不可改。
type UpdateRoleRequest struct {
	Name        string  `json:"name" binding:"required,min=1,max=50"`
	Description *string `json:"description" binding:"omitempty,max=255"`
}

// SetPermissionsRequest 保存角色权限。
type SetPermissionsRequest struct {
	PermissionIDs []string `json:"permissionIds" binding:"required"`
}

// PermissionItem 权限项。
type PermissionItem struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Sort int    `json:"sort"`
}

// PermissionGroup 权限分组。
type PermissionGroup struct {
	GroupKey  string           `json:"groupKey"`
	GroupName string           `json:"groupName"`
	Items     []PermissionItem `json:"items"`
}

// RoleOption 用户管理页的角色下拉项。
type RoleOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

// NewAdminUser 转换用户响应。
func NewAdminUser(row *UserRow) AdminUserDTO {
	return AdminUserDTO{
		ID:          strconv.FormatUint(row.ID, 10),
		Username:    row.Username,
		Phone:       row.Phone,
		Email:       row.Email,
		Department:  row.Department,
		RoleID:      strconv.FormatUint(row.AdminRoleID, 10),
		RoleName:    row.RoleName,
		Status:      row.Status,
		LastLoginAt: formatTimePtr(row.LastLoginAt),
		CreatedAt:   formatTime(row.CreatedAt),
	}
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(shanghai()).Format("2006-01-02 15:04:05")
}

func formatTimePtr(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	s := formatTime(*t)
	return &s
}

func shanghai() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}
