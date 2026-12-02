// Package service 编排后台用户、角色与权限的用例。
package service

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
	"yunshu/backend/internal/module/adminuser/model"
	"yunshu/backend/internal/module/adminuser/repository"
)

const (
	statusActive   = "active"
	statusDisabled = "disabled"
)

var roleCodeRegexp = regexp.MustCompile(`^[a-z][a-z0-9_]{1,49}$`)

// Service 是后台账号用例层。
type Service struct {
	repo *repository.Repository
	log  *slog.Logger
}

// New 构造服务。
func New(repo *repository.Repository, log *slog.Logger) *Service {
	return &Service{repo: repo, log: log}
}

// ListUsers 分页查询用户。
func (s *Service) ListUsers(ctx context.Context, f repository.UserFilter) (response.PageResult[model.AdminUserDTO], error) {
	rows, total, err := s.repo.ListUsers(ctx, f)
	if err != nil {
		return response.PageResult[model.AdminUserDTO]{}, errs.ErrInternal.Wrap(err)
	}
	items := make([]model.AdminUserDTO, 0, len(rows))
	for i := range rows {
		items = append(items, model.NewAdminUser(&rows[i]))
	}
	return response.NewPage(items, f.Page, f.PageSize, total), nil
}

// GetUser 查询用户详情。
func (s *Service) GetUser(ctx context.Context, id uint64) (*model.AdminUserDTO, error) {
	row, err := s.repo.GetUserRow(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrNotFound
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	user := model.NewAdminUser(row)
	return &user, nil
}

// CreateUser 新增后台用户。
func (s *Service) CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.AdminUserDTO, error) {
	username := strings.TrimSpace(req.Username)
	phone := strings.TrimSpace(req.Phone)
	roleID, err := parseID(req.RoleID)
	if err != nil {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "roleId", Message: "角色不存在"})
	}
	if _, err := s.repo.GetRole(ctx, roleID); err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "roleId", Message: "角色不存在"})
		}
		return nil, errs.ErrInternal.Wrap(err)
	}

	exists, err := s.repo.UsernameExists(ctx, username, 0)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if exists {
		return nil, errs.ErrConflict.WithMessage("用户名已存在")
	}
	exists, err = s.repo.PhoneExists(ctx, phone, 0)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if exists {
		return nil, errs.ErrConflict.WithMessage("手机号已被使用")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}

	status := req.Status
	if status == "" {
		status = statusActive
	}
	user := &model.AdminUser{
		Username:     username,
		PasswordHash: string(hash),
		Phone:        &phone,
		Email:        normalizeOptional(req.Email),
		Department:   normalizeOptional(req.Department),
		AdminRoleID:  roleID,
		Status:       status,
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return s.GetUser(ctx, user.ID)
}

// UpdateUser 编辑用户；密码留空不改，状态不在此处修改。
func (s *Service) UpdateUser(ctx context.Context, id uint64, req model.UpdateUserRequest) (*model.AdminUserDTO, error) {
	if _, err := s.GetUser(ctx, id); err != nil {
		return nil, err
	}
	username := strings.TrimSpace(req.Username)
	phone := strings.TrimSpace(req.Phone)
	roleID, err := parseID(req.RoleID)
	if err != nil {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "roleId", Message: "角色不存在"})
	}
	if _, err := s.repo.GetRole(ctx, roleID); err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "roleId", Message: "角色不存在"})
		}
		return nil, errs.ErrInternal.Wrap(err)
	}

	exists, err := s.repo.UsernameExists(ctx, username, id)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if exists {
		return nil, errs.ErrConflict.WithMessage("用户名已存在")
	}
	exists, err = s.repo.PhoneExists(ctx, phone, id)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if exists {
		return nil, errs.ErrConflict.WithMessage("手机号已被使用")
	}

	fields := map[string]any{
		"username":      username,
		"phone":         phone,
		"email":         normalizeOptional(req.Email),
		"department":    normalizeOptional(req.Department),
		"admin_role_id": roleID,
	}
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, errs.ErrInternal.Wrap(err)
		}
		fields["password_hash"] = string(hash)
	}
	if err := s.repo.UpdateUser(ctx, id, fields); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return s.GetUser(ctx, id)
}

// UpdateStatus 启用/禁用用户。
func (s *Service) UpdateStatus(ctx context.Context, id uint64, status string) (*model.AdminUserDTO, error) {
	if _, err := s.GetUser(ctx, id); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateUserStatus(ctx, id, status); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return s.GetUser(ctx, id)
}

// ResetPassword 重置密码为 123456。
func (s *Service) ResetPassword(ctx context.Context, id uint64) error {
	if _, err := s.GetUser(ctx, id); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		return errs.ErrInternal.Wrap(err)
	}
	if err := s.repo.UpdateUserPassword(ctx, id, string(hash)); err != nil {
		return errs.ErrInternal.Wrap(err)
	}
	return nil
}

// BatchUsers 批量启用/禁用/删除。
func (s *Service) BatchUsers(ctx context.Context, req model.BatchUserRequest, actorID uint64) (model.BatchResult, error) {
	result := model.BatchResult{FailedItems: make([]model.FailedItem, 0)}
	for _, raw := range req.IDs {
		id, err := parseID(raw)
		if err != nil {
			result.FailedItems = append(result.FailedItems, model.FailedItem{ID: raw, Reason: "ID 不合法"})
			continue
		}
		if id == actorID && (req.Action == "disable" || req.Action == "delete") {
			result.FailedItems = append(result.FailedItems, model.FailedItem{ID: raw, Reason: "不能操作当前登录账号"})
			continue
		}
		if _, err := s.GetUser(ctx, id); err != nil {
			result.FailedItems = append(result.FailedItems, model.FailedItem{ID: raw, Reason: "用户不存在"})
			continue
		}

		switch req.Action {
		case "enable":
			err = s.repo.UpdateUserStatus(ctx, id, statusActive)
		case "disable":
			err = s.repo.UpdateUserStatus(ctx, id, statusDisabled)
		case "delete":
			err = s.repo.SoftDeleteUser(ctx, id)
		}
		if err != nil {
			s.log.Warn("batch user operation failed", "id", id, "action", req.Action, "err", err)
			result.FailedItems = append(result.FailedItems, model.FailedItem{ID: raw, Reason: "操作失败"})
			continue
		}
		result.SuccessCount++
	}
	return result, nil
}

// ListRoles 查询全部角色（含用户数与权限）。
func (s *Service) ListRoles(ctx context.Context) (response.PageResult[model.Role], error) {
	roles, err := s.repo.ListRoles(ctx)
	if err != nil {
		return response.PageResult[model.Role]{}, errs.ErrInternal.Wrap(err)
	}
	items, err := s.buildRoles(ctx, roles)
	if err != nil {
		return response.PageResult[model.Role]{}, err
	}
	return response.NewPage(items, 1, len(items), int64(len(items))), nil
}

// GetRole 查询角色详情。
func (s *Service) GetRole(ctx context.Context, id uint64) (*model.Role, error) {
	role, err := s.repo.GetRole(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrNotFound
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	items, err := s.buildRoles(ctx, []model.AdminRole{*role})
	if err != nil {
		return nil, err
	}
	return &items[0], nil
}

// CreateRole 新增角色。
func (s *Service) CreateRole(ctx context.Context, req model.CreateRoleRequest) (*model.Role, error) {
	name := strings.TrimSpace(req.Name)
	code := strings.TrimSpace(req.Code)
	if !roleCodeRegexp.MatchString(code) {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{
			Field: "code", Message: "编码需以小写字母开头，仅含小写字母、数字、下划线，长度 2–50",
		})
	}
	exists, err := s.repo.RoleCodeExists(ctx, code)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if exists {
		return nil, errs.ErrConflict.WithMessage("角色编码已存在")
	}

	role := &model.AdminRole{
		Name:        name,
		Code:        code,
		Description: normalizeOptional(req.Description),
	}
	if err := s.repo.CreateRole(ctx, role); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return s.GetRole(ctx, role.ID)
}

// UpdateRole 编辑角色名称与描述；超级管理员角色受保护。
func (s *Service) UpdateRole(ctx context.Context, id uint64, req model.UpdateRoleRequest) (*model.Role, error) {
	role, err := s.repo.GetRole(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrNotFound
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	if role.IsSuper {
		return nil, errs.ErrForbidden.WithMessage("超级管理员角色受保护，不可编辑")
	}
	if err := s.repo.UpdateRole(ctx, id, strings.TrimSpace(req.Name), normalizeOptional(req.Description)); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return s.GetRole(ctx, id)
}

// SetPermissions 全量保存角色权限。
func (s *Service) SetPermissions(ctx context.Context, id uint64, rawIDs []string) (*model.Role, error) {
	role, err := s.repo.GetRole(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrNotFound
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	if role.IsSuper {
		return nil, errs.ErrForbidden.WithMessage("超级管理员角色默认拥有全部权限，不可修改")
	}

	ids, err := parseIDList(rawIDs)
	if err != nil {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "permissionIds", Message: "权限 ID 不合法"})
	}
	permissions, err := s.repo.PermissionsByIDs(ctx, ids)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if len(permissions) != len(ids) {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "permissionIds", Message: "包含不存在的权限"})
	}
	if err := s.repo.ReplaceRolePermissions(ctx, id, ids); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return s.GetRole(ctx, id)
}

// DeleteRole 删除角色；内置角色或仍有用户时拒绝。
func (s *Service) DeleteRole(ctx context.Context, id uint64) error {
	role, err := s.repo.GetRole(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return errs.ErrNotFound
		}
		return errs.ErrInternal.Wrap(err)
	}
	if role.IsBuiltin || role.IsSuper {
		return errs.ErrRelatedData.WithMessage("内置角色不可删除")
	}
	count, err := s.repo.CountUsersByRole(ctx, id)
	if err != nil {
		return errs.ErrInternal.Wrap(err)
	}
	if count > 0 {
		return errs.ErrRelatedData.WithMessage(fmt.Sprintf("该角色下仍有 %d 个用户，无法删除", count))
	}
	if err := s.repo.SoftDeleteRole(ctx, id); err != nil {
		return errs.ErrInternal.Wrap(err)
	}
	return nil
}

// PermissionTree 返回 9 组权限树。
func (s *Service) PermissionTree(ctx context.Context) ([]model.PermissionGroup, error) {
	permissions, err := s.repo.AllPermissions(ctx)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	groups := make([]model.PermissionGroup, 0, 9)
	index := make(map[string]int, 9)
	for _, p := range permissions {
		position, ok := index[p.GroupKey]
		if !ok {
			position = len(groups)
			index[p.GroupKey] = position
			groups = append(groups, model.PermissionGroup{GroupKey: p.GroupKey, GroupName: p.GroupName})
		}
		groups[position].Items = append(groups[position].Items, model.PermissionItem{
			ID:   strconv.FormatUint(p.ID, 10),
			Code: p.Code,
			Name: p.Name,
			Sort: p.Sort,
		})
	}
	return groups, nil
}

// RoleOptions 返回用户管理页的角色下拉。
func (s *Service) RoleOptions(ctx context.Context) ([]model.RoleOption, error) {
	roles, err := s.repo.RoleOptions(ctx)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	options := make([]model.RoleOption, 0, len(roles))
	for _, role := range roles {
		options = append(options, model.RoleOption{
			ID:   strconv.FormatUint(role.ID, 10),
			Name: role.Name,
			Code: role.Code,
		})
	}
	return options, nil
}

func (s *Service) buildRoles(ctx context.Context, roles []model.AdminRole) ([]model.Role, error) {
	roleIDs := make([]uint64, 0, len(roles))
	for _, role := range roles {
		roleIDs = append(roleIDs, role.ID)
	}
	counts, err := s.repo.CountUsersByRoles(ctx, roleIDs)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	permissionIDs, err := s.repo.PermissionIDsByRoles(ctx, roleIDs)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	permissions, err := s.repo.AllPermissions(ctx)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	permissionByID := make(map[uint64]model.Permission, len(permissions))
	for _, p := range permissions {
		permissionByID[p.ID] = p
	}

	items := make([]model.Role, 0, len(roles))
	for _, role := range roles {
		ids := permissionIDs[role.ID]
		idStrings := make([]string, 0, len(ids))
		tags := make([]string, 0, len(ids))
		for _, permissionID := range ids {
			idStrings = append(idStrings, strconv.FormatUint(permissionID, 10))
			if p, ok := permissionByID[permissionID]; ok {
				tags = append(tags, p.GroupName+"·"+p.Name)
			}
		}
		items = append(items, model.Role{
			ID:             strconv.FormatUint(role.ID, 10),
			Name:           role.Name,
			Code:           role.Code,
			Description:    role.Description,
			IsSuper:        role.IsSuper,
			IsBuiltin:      role.IsBuiltin,
			UserCount:      counts[role.ID],
			PermissionIDs:  idStrings,
			PermissionTags: tags,
		})
	}
	return items, nil
}

func parseID(raw string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	if err != nil || id == 0 {
		return 0, errs.ErrInvalidParam
	}
	return id, nil
}

func parseIDList(raw []string) ([]uint64, error) {
	seen := make(map[uint64]struct{}, len(raw))
	ids := make([]uint64, 0, len(raw))
	for _, item := range raw {
		id, err := parseID(item)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

func normalizeOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
