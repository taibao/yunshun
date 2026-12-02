// Package handler 暴露系统设置 HTTP 接口。
package handler

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	govalidator "github.com/go-playground/validator/v10"

	"yunshu/backend/internal/common/audit"
	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
	fieldvalidator "yunshu/backend/internal/common/validator"
	"yunshu/backend/internal/module/setting/model"
	"yunshu/backend/internal/module/setting/service"
)

const (
	moduleName    = "setting"
	maxUploadSize = 2 << 20
)

// Handler 是系统设置处理器。
type Handler struct {
	svc      *service.Service
	recorder audit.Recorder
	log      *slog.Logger
}

// New 构造处理器。
func New(svc *service.Service, recorder audit.Recorder, log *slog.Logger) *Handler {
	return &Handler{svc: svc, recorder: recorder, log: log}
}

// Get 读取系统设置。
func (h *Handler) Get(c *gin.Context) {
	settings, err := h.svc.Get(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, settings)
}

// UpdateBasic 保存基本设置。
func (h *Handler) UpdateBasic(c *gin.Context) {
	var req model.UpdateBasicRequest
	if !bindJSON(c, &req) {
		return
	}
	basic, err := h.svc.UpdateBasic(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "修改基本设置", basic.PlatformName, nil)
	response.OK(c, basic)
}

// UpdateAI 保存 AI 配置。
func (h *Handler) UpdateAI(c *gin.Context) {
	var req model.UpdateAIRequest
	if !bindJSON(c, &req) {
		return
	}
	aiSettings, err := h.svc.UpdateAI(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "修改 AI 配置", aiSettings.Provider+"/"+aiSettings.Model, gin.H{"enabled": aiSettings.Enabled})
	response.OK(c, aiSettings)
}

// TestAI 测试 AI 连接。
func (h *Handler) TestAI(c *gin.Context) {
	var req model.TestAIRequest
	if !bindJSON(c, &req) {
		return
	}
	result, err := h.svc.TestAI(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, result)
}

// UploadAsset 上传 Logo / 默认头像。
func (h *Handler) UploadAsset(c *gin.Context) {
	assetType := strings.TrimSpace(c.PostForm("type"))
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "file", Message: "请选择文件"}))
		return
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(fileHeader.Filename)), ".")
	if !service.AllowedAsset(assetType, ext) {
		response.Fail(c, errs.ErrInvalidParam.WithMessage("仅支持 jpg/jpeg/png/webp，类型为 logo 或 avatar"))
		return
	}
	if fileHeader.Size <= 0 || fileHeader.Size > maxUploadSize {
		response.Fail(c, errs.ErrInvalidParam.WithMessage("文件大小需在 2MB 以内"))
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		response.Fail(c, errs.ErrInternal.Wrap(err))
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxUploadSize+1))
	if err != nil {
		response.Fail(c, errs.ErrInternal.Wrap(err))
		return
	}
	if len(data) > maxUploadSize {
		response.Fail(c, errs.ErrInvalidParam.WithMessage("文件大小需在 2MB 以内"))
		return
	}
	contentType := http.DetectContentType(data)
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		response.Fail(c, errs.ErrInvalidParam.WithMessage("文件内容不是受支持的图片格式"))
		return
	}

	result, err := h.svc.UploadAsset(c.Request.Context(), assetType, ext, data)
	if err != nil {
		response.Fail(c, err)
		return
	}
	h.record(c, "上传设置资源", assetType, gin.H{"url": result.URL})
	response.OK(c, result)
}

func (h *Handler) record(c *gin.Context, action, target string, detail any) {
	if h.recorder == nil {
		return
	}
	if err := h.recorder.Record(c.Request.Context(), audit.FromGin(c, moduleName, action, target, detail)); err != nil {
		h.log.Warn("write operation log failed", "action", action, "err", err)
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
