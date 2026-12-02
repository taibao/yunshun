// Package auth 负责学员与后台两套账号的登录、令牌刷新、注销与当前用户查询。
//
// 覆盖模块 P-01、S-01；短信验证码（S-05）与注册、找回密码在后续迭代补齐。
package auth

import (
	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/module/auth/handler"
	"yunshu/backend/internal/module/auth/repository"
	"yunshu/backend/internal/module/auth/service"
	"yunshu/backend/internal/module/contract"
)

// Register 注册认证路由。
func Register(d contract.Deps, g contract.Groups, recorder audit.Recorder) {
	repo := repository.New(d.DB)
	svc := service.New(repo, d.JWT, d.Session, d.Logger)
	h := handler.New(svc, recorder, d.Logger)

	g.PortalPublic.POST("/auth/login", h.StudentLogin)
	g.PortalPublic.POST("/auth/refresh", h.StudentRefresh)
	g.PortalAuth.GET("/auth/me", h.StudentMe)
	g.PortalAuth.POST("/auth/logout", h.StudentLogout)

	g.AdminPublic.POST("/auth/login", h.AdminLogin)
	g.AdminPublic.POST("/auth/refresh", h.AdminRefresh)
	g.AdminAuth.GET("/auth/me", h.AdminMe)
	g.AdminAuth.POST("/auth/logout", h.AdminLogout)
}
