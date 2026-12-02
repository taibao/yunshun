// Package adminuser 负责后台用户、角色与权限管理（A-08 / A-09）。
package adminuser

import (
	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/module/adminuser/handler"
	"yunshu/backend/internal/module/adminuser/repository"
	"yunshu/backend/internal/module/adminuser/service"
	"yunshu/backend/internal/module/contract"
	"yunshu/backend/internal/security/rbac"
)

// Register 注册用户与角色路由。
func Register(d contract.Deps, g contract.Groups, recorder audit.Recorder, logs audit.LogReader) {
	repo := repository.New(d.DB)
	svc := service.New(repo, d.Logger)
	h := handler.New(svc, recorder, logs, d.Logger)

	// 用户管理
	g.AdminAuth.GET("/users", rbac.Require("user:view"), h.ListUsers)
	g.AdminAuth.POST("/users", rbac.Require("user:add"), h.CreateUser)
	g.AdminAuth.POST("/users/batch", rbac.Require("user:view"), h.BatchUsers)
	g.AdminAuth.GET("/users/:id/logs", rbac.RequireAll("user:view", "system:log_view"), h.UserLogs)
	g.AdminAuth.GET("/users/:id", rbac.Require("user:view"), h.GetUser)
	g.AdminAuth.PUT("/users/:id", rbac.Require("user:edit"), h.UpdateUser)
	g.AdminAuth.PATCH("/users/:id/status", rbac.Require("user:disable"), h.UpdateStatus)
	g.AdminAuth.POST("/users/:id/reset-password", rbac.Require("user:edit"), h.ResetPassword)

	// 角色管理（除只读选项外仅超级管理员）
	g.AdminAuth.GET("/roles/options", rbac.Require("user:view"), h.RoleOptions)
	g.AdminAuth.GET("/roles", rbac.RequireSuper(), h.ListRoles)
	g.AdminAuth.POST("/roles", rbac.RequireSuper(), h.CreateRole)
	g.AdminAuth.GET("/roles/:id", rbac.RequireSuper(), h.GetRole)
	g.AdminAuth.PUT("/roles/:id", rbac.RequireSuper(), h.UpdateRole)
	g.AdminAuth.PUT("/roles/:id/permissions", rbac.RequireSuper(), h.SetPermissions)
	g.AdminAuth.DELETE("/roles/:id", rbac.RequireSuper(), h.DeleteRole)
	g.AdminAuth.GET("/permissions", rbac.RequireSuper(), h.PermissionTree)
}
