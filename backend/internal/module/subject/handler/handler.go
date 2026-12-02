// Package handler 暴露学科与阶段管理接口。
package handler

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	govalidator "github.com/go-playground/validator/v10"

	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
	fieldvalidator "yunshu/backend/internal/common/validator"
	"yunshu/backend/internal/module/subject/model"
	"yunshu/backend/internal/module/subject/service"
)

const moduleName = "subject"

// Handler 是学科与阶段处理器。
type Handler struct {
	svc      *service.Service
	recorder audit.Recorder
	log      *slog.Logger
}

// New 构造处理器。
func New(svc *service.Service, recorder audit.Recorder, log *slog.Logger) *Handler {
	return &Handler{svc: svc, recorder: recorder, log: log}
}

// ListSubjects 学科列表。
func (h *Handler) ListSubjects(c *gin.Context) {
	page, pageSize, err := parsePage(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	result, err := h.svc.ListSubjects(c.Request.Context(), c.Query("keyword"), page, pageSize)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// Stats 统计卡。
func (h *Handler) Stats(c *gin.Context) {
	stats, err := h.svc.Stats(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, stats)
}

// GetSubject 学科详情。
func (h *Handler) GetSubject(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	subject, err := h.svc.GetSubject(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, subject)
}

// CreateSubject 新增学科。
func (h *Handler) CreateSubject(c *gin.Context) {
	var req model.SubjectRequest
	if !bindJSON(c, &req) {
		return
	}
	subject, err := h.svc.CreateSubject(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "新增学科", subject.Name, nil)
	response.Created(c, subject)
}

// UpdateSubject 编辑学科。
func (h *Handler) UpdateSubject(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req model.SubjectRequest
	if !bindJSON(c, &req) {
		return
	}
	subject, err := h.svc.UpdateSubject(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "编辑学科", subject.Name, nil)
	response.OK(c, subject)
}

// DeleteSubject 删除学科。
func (h *Handler) DeleteSubject(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	subject, err := h.svc.GetSubject(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteSubject(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "删除学科", subject.Name, nil)
	response.OK(c, gin.H{"deleted": true})
}

// ListCatalogs 全部阶段（可按学科筛选）。
func (h *Handler) ListCatalogs(c *gin.Context) {
	page, pageSize, err := parsePage(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	var subjectID uint64
	if raw := strings.TrimSpace(c.Query("subjectId")); raw != "" {
		subjectID, err = strconv.ParseUint(raw, 10, 64)
		if err != nil {
			response.Fail(c, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "subjectId", Message: "学科 ID 不合法"}))
			return
		}
	}
	result, err := h.svc.ListCatalogs(c.Request.Context(), subjectID, page, pageSize)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// ListSubjectCatalogs 学科下阶段列表。
func (h *Handler) ListSubjectCatalogs(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	page, pageSize, err := parsePage(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	result, err := h.svc.ListSubjectCatalogs(c.Request.Context(), id, page, pageSize)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// CreateCatalog 新增阶段。
func (h *Handler) CreateCatalog(c *gin.Context) {
	subjectID, ok := pathID(c)
	if !ok {
		return
	}
	var req model.CatalogCreateRequest
	if !bindJSON(c, &req) {
		return
	}
	catalog, err := h.svc.CreateCatalog(c.Request.Context(), subjectID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "新增阶段", catalog.Name, gin.H{"subjectId": catalog.SubjectID})
	response.Created(c, catalog)
}

// UpdateCatalog 编辑阶段。
func (h *Handler) UpdateCatalog(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req model.CatalogUpdateRequest
	if !bindJSON(c, &req) {
		return
	}
	catalog, err := h.svc.UpdateCatalog(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "编辑阶段", catalog.Name, gin.H{"subjectId": catalog.SubjectID})
	response.OK(c, catalog)
}

// DeleteCatalog 删除阶段。
func (h *Handler) DeleteCatalog(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	catalog, err := h.svc.GetCatalog(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.svc.DeleteCatalog(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "删除阶段", catalog.Name, gin.H{"subjectId": catalog.SubjectID})
	response.OK(c, gin.H{"deleted": true})
}

// SortCatalog 阶段上移/下移。
func (h *Handler) SortCatalog(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req model.CatalogSortRequest
	if !bindJSON(c, &req) {
		return
	}
	catalogs, err := h.svc.SortCatalog(c.Request.Context(), id, req.Direction)
	if err != nil {
		response.Fail(c, err)
		return
	}
	target := ""
	for _, item := range catalogs {
		if item.ID == strconv.FormatUint(id, 10) {
			target = item.Name
			break
		}
	}
	h.record(c, "调整阶段顺序", target, gin.H{"direction": req.Direction})
	response.OK(c, gin.H{"catalogs": catalogs})
}

func (h *Handler) record(c *gin.Context, action, target string, detail any) {
	if h.recorder == nil {
		return
	}
	if err := h.recorder.Record(c.Request.Context(), audit.FromGin(c, moduleName, action, target, detail)); err != nil {
		h.log.Warn("write operation log failed", "action", action, "err", err)
	}
}

func parsePage(c *gin.Context) (int, int, error) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		return 0, 0, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "page", Message: "页码必须为正整数"})
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if err != nil || pageSize < 1 || pageSize > 100 {
		return 0, 0, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "pageSize", Message: "每页条数需在 1–100 之间"})
	}
	return page, pageSize, nil
}

func pathID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Fail(c, errs.ErrNotFound)
		return 0, false
	}
	return id, true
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
