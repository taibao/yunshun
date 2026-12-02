// Package setting 负责基本信息、AI 配置与预留安全设置（A-11）。
package setting

import (
	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/module/contract"
	"yunshu/backend/internal/module/setting/handler"
	"yunshu/backend/internal/module/setting/repository"
	"yunshu/backend/internal/module/setting/service"
	"yunshu/backend/internal/security/rbac"
)

// Register 注册系统设置路由（需 system:setting）。
func Register(d contract.Deps, g contract.Groups, recorder audit.Recorder) {
	repo := repository.New(d.DB)
	svc := service.New(repo, d.Config, d.Storage, d.Logger)
	h := handler.New(svc, recorder, d.Logger)
	require := rbac.Require("system:setting")

	g.AdminAuth.GET("/settings", require, h.Get)
	g.AdminAuth.PUT("/settings/basic", require, h.UpdateBasic)
	g.AdminAuth.PUT("/settings/ai", require, h.UpdateAI)
	g.AdminAuth.POST("/settings/ai/test", require, h.TestAI)
	g.AdminAuth.POST("/settings/assets", require, h.UploadAsset)
}
