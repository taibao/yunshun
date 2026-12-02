// Package subject 负责学科与阶段管理（A-02）。
package subject

import (
	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/module/contract"
	"yunshu/backend/internal/module/subject/handler"
	"yunshu/backend/internal/module/subject/repository"
	"yunshu/backend/internal/module/subject/service"
	"yunshu/backend/internal/security/rbac"
)

// Register 注册学科与阶段路由。
func Register(d contract.Deps, g contract.Groups, recorder audit.Recorder) {
	repo := repository.New(d.DB)
	svc := service.New(repo)
	h := handler.New(svc, recorder, d.Logger)

	view := rbac.Require("subject:view")
	add := rbac.Require("subject:add")
	edit := rbac.Require("subject:edit")
	remove := rbac.Require("subject:delete")

	// 静态路径必须先于 /:id 注册。
	g.AdminAuth.GET("/subjects/stats", view, h.Stats)
	g.AdminAuth.GET("/subjects", view, h.ListSubjects)
	g.AdminAuth.POST("/subjects", add, h.CreateSubject)
	g.AdminAuth.GET("/subjects/:id/catalogs", view, h.ListSubjectCatalogs)
	g.AdminAuth.GET("/subjects/:id", view, h.GetSubject)
	g.AdminAuth.PUT("/subjects/:id", edit, h.UpdateSubject)
	g.AdminAuth.DELETE("/subjects/:id", remove, h.DeleteSubject)

	g.AdminAuth.GET("/catalogs", view, h.ListCatalogs)
	g.AdminAuth.POST("/subjects/:id/catalogs", add, h.CreateCatalog)
	g.AdminAuth.PUT("/catalogs/:id", edit, h.UpdateCatalog)
	g.AdminAuth.DELETE("/catalogs/:id", remove, h.DeleteCatalog)
	g.AdminAuth.PATCH("/catalogs/:id/sort", edit, h.SortCatalog)
}
