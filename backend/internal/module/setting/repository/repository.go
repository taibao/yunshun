// Package repository 提供系统设置的数据访问。
package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"yunshu/backend/internal/module/setting/model"
)

// Repository 是 system_setting / ai_config 的访问层。
type Repository struct {
	db *gorm.DB
}

// New 构造仓储。
func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// GetSettings 查询全部系统设置。
func (r *Repository) GetSettings(ctx context.Context) ([]model.SystemSetting, error) {
	var settings []model.SystemSetting
	err := r.db.WithContext(ctx).Order("id").Find(&settings).Error
	return settings, err
}

// UpsertSetting 写入或更新单个配置项。
func (r *Repository) UpsertSetting(ctx context.Context, key, value, valueType, group, description string) error {
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO system_setting (setting_key, setting_value, value_type, setting_group, description)
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			setting_value = VALUES(setting_value),
			value_type = VALUES(value_type),
			setting_group = VALUES(setting_group),
			description = VALUES(description)`,
		key, value, valueType, group, description,
	).Error
}

// GetAIConfig 查询单行 AI 配置；不存在返回 (nil, nil)。
func (r *Repository) GetAIConfig(ctx context.Context) (*model.AIConfig, error) {
	var config model.AIConfig
	if err := r.db.WithContext(ctx).Where("id = 1").First(&config).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &config, nil
}

// UpdateAIConfig 更新单行 AI 配置。
func (r *Repository) UpdateAIConfig(ctx context.Context, fields map[string]any) error {
	return r.db.WithContext(ctx).Model(&model.AIConfig{}).Where("id = 1").Updates(fields).Error
}
