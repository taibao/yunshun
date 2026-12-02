// Package oplog 负责操作日志的写入、查询、导出与清空。
package oplog

import (
	"yunshu/backend/internal/module/contract"
	"yunshu/backend/internal/module/oplog/handler"
	"yunshu/backend/internal/module/oplog/repository"
	"yunshu/backend/internal/module/oplog/service"
	"yunshu/backend/internal/security/rbac"
)

// NewService 构造日志服务，供其他模块作为 audit.Recorder / audit.LogReader 使用。
func NewService(d contract.Deps) *service.Service {
	return service.New(repository.New(d.DB), d.Logger)
}

// Register 注册日志路由。
func Register(d contract.Deps, g contract.Groups, svc *service.Service) {
	h := handler.New(svc, d.Logger)

	// 静态路径需先于 /:id 注册，避免被参数路由吞掉。
	g.AdminAuth.GET("/logs/export", rbac.Require("system:log_view"), h.Export)
	g.AdminAuth.GET("/logs", rbac.Require("system:log_view"), h.List)
	g.AdminAuth.GET("/logs/:id", rbac.Require("system:log_view"), h.Get)
	g.AdminAuth.POST("/logs/clear", rbac.RequireSuper(), h.Clear)
}
