// Package model 定义系统设置实体与传输对象。
package model

import "time"

// SystemSetting 对应 system_setting 表。
type SystemSetting struct {
	ID           uint64    `gorm:"column:id;primaryKey"`
	SettingKey   string    `gorm:"column:setting_key"`
	SettingValue *string   `gorm:"column:setting_value"`
	ValueType    string    `gorm:"column:value_type"`
	SettingGroup string    `gorm:"column:setting_group"`
	Description  *string   `gorm:"column:description"`
	IsSensitive  bool      `gorm:"column:is_sensitive"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

// TableName 指定表名。
func (SystemSetting) TableName() string { return "system_setting" }

// AIConfig 对应 ai_config 表（单行 id=1）。
type AIConfig struct {
	ID              uint8     `gorm:"column:id;primaryKey"`
	Provider        string    `gorm:"column:provider"`
	Model           string    `gorm:"column:model"`
	BaseURL         *string   `gorm:"column:base_url"`
	APIKeyEncrypted *string   `gorm:"column:api_key_encrypted"`
	MaxTokens       *int      `gorm:"column:max_tokens"`
	Temperature     *float64  `gorm:"column:temperature"`
	Enabled         bool      `gorm:"column:enabled"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

// TableName 指定表名。
func (AIConfig) TableName() string { return "ai_config" }
