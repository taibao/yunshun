// Package service 编排系统设置与 AI 配置。
package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/config"
	"yunshu/backend/internal/integration/ai"
	"yunshu/backend/internal/integration/storage"
	"yunshu/backend/internal/module/setting/crypto"
	"yunshu/backend/internal/module/setting/model"
	"yunshu/backend/internal/module/setting/repository"
)

const (
	maxAssetSize = 2 << 20 // 2MB
)

// Service 是系统设置用例层。
type Service struct {
	repo   *repository.Repository
	cfg    *config.Config
	store  *storage.Storage
	logger *slog.Logger
}

// New 构造设置服务。
func New(repo *repository.Repository, cfg *config.Config, store *storage.Storage, log *slog.Logger) *Service {
	return &Service{repo: repo, cfg: cfg, store: store, logger: log}
}

// Get 返回基本设置、AI 配置与预留安全分组。
func (s *Service) Get(ctx context.Context) (*model.Settings, error) {
	settings, err := s.repo.GetSettings(ctx)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	values := make(map[string]string, len(settings))
	for _, item := range settings {
		if item.SettingValue != nil {
			values[item.SettingKey] = *item.SettingValue
		}
	}

	aiConfig, err := s.repo.GetAIConfig(ctx)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}

	result := &model.Settings{
		Basic: model.BasicSettings{
			PlatformName:        values["platform_name"],
			PlatformDescription: values["platform_description"],
			LogoURL:             values["logo_url"],
			DefaultAvatarURL:    values["default_avatar_url"],
		},
		AI:       s.toAISettings(aiConfig),
		Security: map[string]any{},
	}
	return result, nil
}

// UpdateBasic 保存基本设置。
func (s *Service) UpdateBasic(ctx context.Context, req model.UpdateBasicRequest) (*model.BasicSettings, error) {
	name := strings.TrimSpace(req.PlatformName)
	if name == "" {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "platformName", Message: "平台名称不能为空"})
	}
	description := trimmed(req.PlatformDescription)
	logo := trimmed(req.LogoURL)
	avatar := trimmed(req.DefaultAvatarURL)
	for field, value := range map[string]string{"logoUrl": logo, "defaultAvatarUrl": avatar} {
		if value != "" && !validURL(value) {
			return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: field, Message: "URL 格式不正确"})
		}
	}

	items := []struct {
		key, value, valueType, description string
	}{
		{"platform_name", name, "string", "平台名称"},
		{"platform_description", description, "string", "平台描述"},
		{"logo_url", logo, "string", "平台 Logo 地址（MinIO）"},
		{"default_avatar_url", avatar, "string", "默认头像地址（MinIO）"},
	}
	for _, item := range items {
		if err := s.repo.UpsertSetting(ctx, item.key, item.value, item.valueType, "basic", item.description); err != nil {
			return nil, errs.ErrInternal.Wrap(err)
		}
	}

	settings, err := s.Get(ctx)
	if err != nil {
		return nil, err
	}
	return &settings.Basic, nil
}

// UpdateAI 保存 AI 配置；apiKey 为空时保留原值，非空时加密存储。
func (s *Service) UpdateAI(ctx context.Context, req model.UpdateAIRequest) (*model.AISettings, error) {
	provider := strings.TrimSpace(req.Provider)
	modelName := strings.TrimSpace(req.Model)
	if provider == "" || modelName == "" {
		return nil, errs.ErrInvalidParam.WithMessage("厂商与模型不能为空")
	}
	baseURL := trimmed(req.BaseURL)
	if baseURL != "" && !validURL(baseURL) {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "baseUrl", Message: "URL 格式不正确"})
	}

	fields := map[string]any{
		"provider": provider,
		"model":    modelName,
		"base_url": nullable(baseURL),
		"enabled":  req.Enabled,
	}
	if req.MaxTokens != nil {
		fields["max_tokens"] = *req.MaxTokens
	}
	if req.Temperature != nil {
		fields["temperature"] = *req.Temperature
	}
	if key := trimmed(req.APIKey); key != "" {
		encrypted, err := crypto.Encrypt(s.cfg.Security.EncryptionKey, key)
		if err != nil {
			return nil, errs.ErrInternal.Wrap(err)
		}
		fields["api_key_encrypted"] = encrypted
	}

	if err := s.repo.UpdateAIConfig(ctx, fields); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	settings, err := s.Get(ctx)
	if err != nil {
		return nil, err
	}
	return &settings.AI, nil
}

// TestAI 使用请求中或已保存的密钥测试连接。
func (s *Service) TestAI(ctx context.Context, req model.TestAIRequest) (*model.TestAIResult, error) {
	saved, err := s.repo.GetAIConfig(ctx)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}

	provider := strings.TrimSpace(req.Provider)
	modelName := strings.TrimSpace(req.Model)
	baseURL := trimmed(req.BaseURL)
	if baseURL == "" && saved != nil && saved.BaseURL != nil {
		baseURL = *saved.BaseURL
	}

	apiKey := trimmed(req.APIKey)
	if apiKey == "" && saved != nil && saved.APIKeyEncrypted != nil {
		decrypted, err := crypto.Decrypt(s.cfg.Security.EncryptionKey, *saved.APIKeyEncrypted)
		if err != nil {
			return nil, errs.ErrInternal.Wrap(err)
		}
		apiKey = decrypted
	}
	if apiKey == "" {
		return &model.TestAIResult{Success: false, Message: "尚未配置 API Key"}, nil
	}

	client := ai.New(ai.Config{
		Provider:       provider,
		BaseURL:        baseURL,
		APIKey:         apiKey,
		Model:          modelName,
		TimeoutSeconds: 30,
	})
	start := time.Now()
	_, err = client.Chat(ctx, []ai.Message{
		{Role: ai.RoleSystem, Content: "你是连接测试助手，只需回复 OK。"},
		{Role: ai.RoleUser, Content: "ping"},
	}, ai.ChatOptions{MaxTokens: 8, Temperature: 0})
	latency := time.Since(start).Milliseconds()
	if err != nil {
		s.logger.Warn("ai connection test failed", "provider", provider, "model", modelName, "err", err)
		return &model.TestAIResult{Success: false, LatencyMs: latency, Message: "连接失败，请检查 Base URL、模型与 API Key"}, nil
	}
	return &model.TestAIResult{Success: true, LatencyMs: latency, Message: "连接成功"}, nil
}

// AllowedAsset 判断资源类型与文件扩展名是否合法。
func AllowedAsset(assetType, ext string) bool {
	switch assetType {
	case "logo", "avatar":
	default:
		return false
	}
	switch strings.ToLower(ext) {
	case "jpg", "jpeg", "png", "webp":
		return true
	default:
		return false
	}
}

// UploadAsset 上传 Logo / 默认头像到 MinIO。
func (s *Service) UploadAsset(ctx context.Context, assetType, ext string, data []byte) (*model.UploadAssetResult, error) {
	if len(data) == 0 || len(data) > maxAssetSize {
		return nil, errs.ErrInvalidParam.WithMessage("文件大小需在 2MB 以内")
	}
	if s.store == nil {
		return nil, errs.ErrStorageUnavailable
	}
	suffix, err := randomHex(6)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	objectName := fmt.Sprintf("settings/%s/%d-%s.%s", assetType, time.Now().Unix(), suffix, strings.ToLower(ext))
	contentType := "image/" + strings.ToLower(ext)
	if strings.EqualFold(ext, "jpg") {
		contentType = "image/jpeg"
	}
	url, err := s.store.Upload(ctx, objectName, bytes.NewReader(data), int64(len(data)), contentType)
	if err != nil {
		return nil, errs.ErrStorageUnavailable.Wrap(err)
	}
	return &model.UploadAssetResult{URL: url}, nil
}

func (s *Service) toAISettings(config *model.AIConfig) model.AISettings {
	if config == nil {
		return model.AISettings{Provider: "deepseek", Enabled: false, HasAPIKey: false}
	}
	result := model.AISettings{
		Provider:    config.Provider,
		Model:       config.Model,
		BaseURL:     config.BaseURL,
		MaxTokens:   config.MaxTokens,
		Temperature: config.Temperature,
		Enabled:     config.Enabled,
	}
	if config.APIKeyEncrypted != nil && *config.APIKeyEncrypted != "" {
		result.HasAPIKey = true
		plaintext, err := crypto.Decrypt(s.cfg.Security.EncryptionKey, *config.APIKeyEncrypted)
		if err == nil {
			masked := crypto.Mask(plaintext)
			result.APIKeyMasked = &masked
		}
	}
	return result
}

func trimmed(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func nullable(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func validURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
