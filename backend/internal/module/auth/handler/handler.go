// Package handler 暴露认证模块的 HTTP 接口。
package handler

import (
	"errors"
	"log/slog"
	"strconv"

	"github.com/gin-gonic/gin"
	govalidator "github.com/go-playground/validator/v10"

	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/common/ctxkeys"
	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
	fieldvalidator "yunshu/backend/internal/common/validator"
	"yunshu/backend/internal/module/auth/model"
	"yunshu/backend/internal/module/auth/service"
	"yunshu/backend/internal/security/jwt"
)

// Handler 是认证 HTTP 处理器。
type Handler struct {
	svc      *service.Service
	recorder audit.Recorder
	log      *slog.Logger
}

// New 构造处理器。
func New(svc *service.Service, recorder audit.Recorder, log *slog.Logger) *Handler {
	return &Handler{svc: svc, recorder: recorder, log: log}
}

// StudentLogin 学员登录。
func (h *Handler) StudentLogin(c *gin.Context) {
	var req model.StudentLoginRequest
	if !bindJSON(c, &req) {
		return
	}
	result, err := h.svc.LoginStudent(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// StudentRefresh 学员刷新令牌。
func (h *Handler) StudentRefresh(c *gin.Context) {
	var req model.RefreshRequest
	if !bindJSON(c, &req) {
		return
	}
	result, err := h.svc.RefreshStudent(c.Request.Context(), req.RefreshToken)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// StudentMe 当前学员资料。
func (h *Handler) StudentMe(c *gin.Context) {
	profile, err := h.svc.StudentMe(c.Request.Context(), c.GetString(ctxkeys.UserID))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, profile)
}

// StudentLogout 学员注销。
func (h *Handler) StudentLogout(c *gin.Context) {
	h.svc.Logout(c.Request.Context(), claimsFrom(c))
	response.OK(c, model.LogoutResponse{LoggedOut: true})
}

// AdminLogin 后台登录。
func (h *Handler) AdminLogin(c *gin.Context) {
	var req model.AdminLoginRequest
	if !bindJSON(c, &req) {
		return
	}
	result, err := h.svc.LoginAdmin(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.recordLogin(c, result.Admin)
	response.OK(c, result)
}

// AdminRefresh 后台刷新令牌。
func (h *Handler) AdminRefresh(c *gin.Context) {
	var req model.RefreshRequest
	if !bindJSON(c, &req) {
		return
	}
	result, err := h.svc.RefreshAdmin(c.Request.Context(), req.RefreshToken)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// AdminMe 当前后台用户、角色与权限。
func (h *Handler) AdminMe(c *gin.Context) {
	result, err := h.svc.AdminMe(c.Request.Context(), c.GetString(ctxkeys.UserID))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// AdminLogout 后台注销。
func (h *Handler) AdminLogout(c *gin.Context) {
	claims := claimsFrom(c)
	h.svc.Logout(c.Request.Context(), claims)
	if claims != nil && h.recorder != nil {
		target := c.GetString(ctxkeys.OperatorName)
		if err := h.recorder.Record(c.Request.Context(), audit.FromGin(c, "auth", "退出后台", target, nil)); err != nil {
			h.log.Warn("write operation log failed", "action", "退出后台", "err", err)
		}
	}
	response.OK(c, model.LogoutResponse{LoggedOut: true})
}

func (h *Handler) recordLogin(c *gin.Context, admin model.AdminUserProfile) {
	if h.recorder == nil {
		return
	}
	adminUserID, _ := strconv.ParseUint(admin.ID, 10, 64)
	entry := audit.Entry{
		AdminUserID:  adminUserID,
		OperatorName: admin.Username,
		Module:       "auth",
		Action:       "登录后台",
		Target:       admin.Username,
		IP:           c.ClientIP(),
		UserAgent:    c.Request.UserAgent(),
	}
	if err := h.recorder.Record(c.Request.Context(), entry); err != nil {
		h.log.Warn("write operation log failed", "action", "登录后台", "err", err)
	}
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

func claimsFrom(c *gin.Context) *jwt.Claims {
	value, exists := c.Get(ctxkeys.Claims)
	if !exists {
		return nil
	}
	claims, _ := value.(*jwt.Claims)
	return claims
}
