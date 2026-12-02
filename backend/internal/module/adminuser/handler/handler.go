// Package handler 暴露后台用户与角色管理接口。
package handler

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	govalidator "github.com/go-playground/validator/v10"

	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/common/ctxkeys"
	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
	fieldvalidator "yunshu/backend/internal/common/validator"
	"yunshu/backend/internal/module/adminuser/model"
	"yunshu/backend/internal/module/adminuser/repository"
	"yunshu/backend/internal/module/adminuser/service"
	"yunshu/backend/internal/security/rbac"
)

const moduleName = "adminuser"

// Handler 是后台账号 HTTP 处理器。
type Handler struct {
	svc      *service.Service
	recorder audit.Recorder
	logs     audit.LogReader
	log      *slog.Logger
}

// New 构造处理器。
func New(svc *service.Service, recorder audit.Recorder, logs audit.LogReader, log *slog.Logger) *Handler {
	return &Handler{svc: svc, recorder: recorder, logs: logs, log: log}
}

// ListUsers 用户列表。
func (h *Handler) ListUsers(c *gin.Context) {
	page, err := parsePage(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	var roleID uint64
	if raw := strings.TrimSpace(c.Query("roleId")); raw != "" {
		roleID, err = strconv.ParseUint(raw, 10, 64)
		if err != nil {
			response.Fail(c, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "roleId", Message: "角色 ID 不合法"}))
			return
		}
	}
	result, err := h.svc.ListUsers(c.Request.Context(), repository.UserFilter{
		Keyword:  strings.TrimSpace(c.Query("keyword")),
		RoleID:   roleID,
		Status:   strings.TrimSpace(c.Query("status")),
		Page:     page.page,
		PageSize: page.pageSize,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// CreateUser 新增用户。
func (h *Handler) CreateUser(c *gin.Context) {
	var req model.CreateUserRequest
	if !bindJSON(c, &req) {
		return
	}
	user, err := h.svc.CreateUser(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "新增用户", user.Username, gin.H{"roleId": user.RoleID, "status": user.Status})
	response.Created(c, user)
}

// GetUser 用户详情。
func (h *Handler) GetUser(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	user, err := h.svc.GetUser(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, user)
}

// UpdateUser 编辑用户。
func (h *Handler) UpdateUser(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req model.UpdateUserRequest
	if !bindJSON(c, &req) {
		return
	}
	user, err := h.svc.UpdateUser(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "编辑用户", user.Username, gin.H{"roleId": user.RoleID})
	response.OK(c, user)
}

// UpdateStatus 启用/禁用用户。
func (h *Handler) UpdateStatus(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req model.UpdateStatusRequest
	if !bindJSON(c, &req) {
		return
	}
	if req.Status == "disabled" && id == currentUserID(c) {
		response.Fail(c, errs.ErrInvalidParam.WithMessage("不能禁用当前登录账号"))
		return
	}
	user, err := h.svc.UpdateStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		response.Fail(c, err)
		return
	}
	action := "启用用户"
	if req.Status == "disabled" {
		action = "禁用用户"
	}
	h.record(c, action, user.Username, nil)
	response.OK(c, user)
}

// ResetPassword 重置密码。
func (h *Handler) ResetPassword(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	user, err := h.svc.GetUser(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.ResetPassword(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "重置密码", user.Username, nil)
	response.OK(c, gin.H{"reset": true})
}

// BatchUsers 批量启用/禁用/删除。
func (h *Handler) BatchUsers(c *gin.Context) {
	var req model.BatchUserRequest
	if !bindJSON(c, &req) {
		return
	}
	if req.Action == "delete" && !rbac.IsSuper(c) {
		response.Fail(c, errs.ErrForbidden.WithMessage("仅超级管理员可删除用户"))
		return
	}
	if (req.Action == "enable" || req.Action == "disable") && !rbac.Has(c, "user:disable") {
		response.Fail(c, errs.ErrForbidden.WithMessage("缺少 user:disable 权限"))
		return
	}

	result, err := h.svc.BatchUsers(c.Request.Context(), req, currentUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	actionLabels := map[string]string{"enable": "批量启用用户", "disable": "批量禁用用户", "delete": "批量删除用户"}
	h.record(c, actionLabels[req.Action], strings.Join(req.IDs, ","), gin.H{
		"ids":          req.IDs,
		"successCount": result.SuccessCount,
		"failedCount":  len(result.FailedItems),
	})
	response.OK(c, result)
}

// UserLogs 用户最近操作日志。
func (h *Handler) UserLogs(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	limit := 10
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 50 {
			response.Fail(c, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "limit", Message: "limit 需在 1–50 之间"}))
			return
		}
		limit = value
	}
	items, err := h.logs.ListByAdminUser(c.Request.Context(), id, limit)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"items": items})
}

// ListRoles 角色列表。
func (h *Handler) ListRoles(c *gin.Context) {
	result, err := h.svc.ListRoles(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// GetRole 角色详情。
func (h *Handler) GetRole(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	role, err := h.svc.GetRole(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, role)
}

// CreateRole 新增角色。
func (h *Handler) CreateRole(c *gin.Context) {
	var req model.CreateRoleRequest
	if !bindJSON(c, &req) {
		return
	}
	role, err := h.svc.CreateRole(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "新增角色", role.Name, gin.H{"code": role.Code})
	response.Created(c, role)
}

// UpdateRole 编辑角色。
func (h *Handler) UpdateRole(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req model.UpdateRoleRequest
	if !bindJSON(c, &req) {
		return
	}
	role, err := h.svc.UpdateRole(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "编辑角色", role.Name, nil)
	response.OK(c, role)
}

// SetPermissions 保存角色权限。
func (h *Handler) SetPermissions(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req model.SetPermissionsRequest
	if !bindJSON(c, &req) {
		return
	}
	role, err := h.svc.SetPermissions(c.Request.Context(), id, req.PermissionIDs)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "设置角色权限", role.Name, gin.H{"permissionCount": len(role.PermissionIDs)})
	response.OK(c, role)
}

// DeleteRole 删除角色。
func (h *Handler) DeleteRole(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	role, err := h.svc.GetRole(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteRole(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "删除角色", role.Name, gin.H{"code": role.Code})
	response.OK(c, gin.H{"deleted": true})
}

// PermissionTree 权限树。
func (h *Handler) PermissionTree(c *gin.Context) {
	groups, err := h.svc.PermissionTree(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"groups": groups})
}

// RoleOptions 角色只读选项（用户管理下拉）。
func (h *Handler) RoleOptions(c *gin.Context) {
	options, err := h.svc.RoleOptions(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"items": options})
}

func (h *Handler) record(c *gin.Context, action, target string, detail any) {
	if h.recorder == nil {
		return
	}
	entry := audit.FromGin(c, moduleName, action, target, detail)
	if err := h.recorder.Record(c.Request.Context(), entry); err != nil {
		h.log.Warn("write operation log failed", "action", action, "err", err)
	}
}

type pageParams struct {
	page     int
	pageSize int
}

func parsePage(c *gin.Context) (pageParams, error) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		return pageParams{}, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "page", Message: "页码必须为正整数"})
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if err != nil || pageSize < 1 || pageSize > 100 {
		return pageParams{}, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "pageSize", Message: "每页条数需在 1–100 之间"})
	}
	return pageParams{page: page, pageSize: pageSize}, nil
}

func pathID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Fail(c, errs.ErrNotFound)
		return 0, false
	}
	return id, true
}

func currentUserID(c *gin.Context) uint64 {
	id, _ := strconv.ParseUint(c.GetString(ctxkeys.UserID), 10, 64)
	return id
}

func bindJSON[T any](c *gin.Context, out *T) bool {
	if err := c.ShouldBindJSON(out); err != nil {
		var validationErrors govalidator.ValidationErrors
		if errors.As(err, &validationErrors) {
			response.Validation(c, fieldvalidator.Fields(err)...)
			return false
		}
		response.Fail(c, errs.ErrMalformedBody)
		return false
	}
	return true
}
