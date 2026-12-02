// Package handler 暴露操作日志 HTTP 接口。
package handler

import (
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
	"yunshu/backend/internal/module/oplog/model"
	"yunshu/backend/internal/module/oplog/service"
)

const timeLayout = "2006-01-02 15:04:05"

// Handler 是操作日志处理器。
type Handler struct {
	svc *service.Service
	log *slog.Logger
}

// New 构造处理器。
func New(svc *service.Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// List 分页查询日志。
func (h *Handler) List(c *gin.Context) {
	filter, err := parseFilter(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	result, err := h.svc.List(c.Request.Context(), filter)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// Get 日志详情。
func (h *Handler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Fail(c, errs.ErrNotFound)
		return
	}
	item, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

// Export 导出 Excel。
func (h *Handler) Export(c *gin.Context) {
	filter, err := parseFilter(c)
	if err != nil {
		response.Fail(c, err)
		return
	}
	data, filename, err := h.svc.Export(c.Request.Context(), filter)
	if err != nil {
		response.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filename))
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// Clear 清空日志（仅超级管理员，由路由中间件保证）。
func (h *Handler) Clear(c *gin.Context) {
	var req struct {
		Confirm bool `json:"confirm"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errs.ErrMalformedBody)
		return
	}
	if !req.Confirm {
		response.Fail(c, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "confirm", Message: "请确认清空操作"}))
		return
	}

	entry := audit.FromGin(c, "log", "清空操作日志", "所有操作日志", nil)
	deleted, err := h.svc.Clear(c.Request.Context(), entry)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deletedCount": deleted})
}

func parseFilter(c *gin.Context) (model.Filter, error) {
	page, err := parsePositive(c.DefaultQuery("page", "1"), 1)
	if err != nil {
		return model.Filter{}, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "page", Message: "页码必须为正整数"})
	}
	pageSize, err := parsePositive(c.DefaultQuery("pageSize", "20"), 20)
	if err != nil || pageSize > 100 {
		return model.Filter{}, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "pageSize", Message: "每页条数需在 1–100 之间"})
	}

	keyword := strings.TrimSpace(c.Query("keyword"))
	if len([]rune(keyword)) > 100 {
		return model.Filter{}, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "keyword", Message: "关键词不能超过 100 字"})
	}

	start, err := parseTimeQuery(c.Query("startTime"), "startTime")
	if err != nil {
		return model.Filter{}, err
	}
	end, err := parseTimeQuery(c.Query("endTime"), "endTime")
	if err != nil {
		return model.Filter{}, err
	}

	return model.Filter{
		Keyword:   keyword,
		Module:    strings.TrimSpace(c.Query("module")),
		Action:    strings.TrimSpace(c.Query("action")),
		StartTime: start,
		EndTime:   end,
		Page:      page,
		PageSize:  pageSize,
	}, nil
}

func parseTimeQuery(raw, field string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	t, err := time.ParseInLocation(timeLayout, raw, time.Local)
	if err != nil {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: field, Message: "时间格式应为 YYYY-MM-DD HH:mm:ss"})
	}
	return &t, nil
}

func parsePositive(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 {
		return 0, errs.ErrInvalidParam
	}
	return v, nil
}
