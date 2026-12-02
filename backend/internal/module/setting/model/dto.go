package model

// BasicSettings 基本设置。
type BasicSettings struct {
	PlatformName        string `json:"platformName"`
	PlatformDescription string `json:"platformDescription"`
	LogoURL             string `json:"logoUrl"`
	DefaultAvatarURL    string `json:"defaultAvatarUrl"`
}

// AISettings AI 配置，密钥仅返回掩码。
type AISettings struct {
	Provider     string   `json:"provider"`
	Model        string   `json:"model"`
	BaseURL      *string  `json:"baseUrl"`
	APIKeyMasked *string  `json:"apiKeyMasked"`
	HasAPIKey    bool     `json:"hasApiKey"`
	MaxTokens    *int     `json:"maxTokens"`
	Temperature  *float64 `json:"temperature"`
	Enabled      bool     `json:"enabled"`
}

// Settings 聚合响应。
type Settings struct {
	Basic    BasicSettings  `json:"basic"`
	AI       AISettings     `json:"ai"`
	Security map[string]any `json:"security"`
}

// UpdateBasicRequest 保存基本设置。
type UpdateBasicRequest struct {
	PlatformName        string  `json:"platformName" binding:"required,min=1,max=50"`
	PlatformDescription *string `json:"platformDescription" binding:"omitempty,max=500"`
	LogoURL             *string `json:"logoUrl" binding:"omitempty,max=500"`
	DefaultAvatarURL    *string `json:"defaultAvatarUrl" binding:"omitempty,max=500"`
}

// UpdateAIRequest 保存 AI 配置；apiKey 留空保持原值。
type UpdateAIRequest struct {
	Provider    string   `json:"provider" binding:"required,max=30"`
	Model       string   `json:"model" binding:"required,max=50"`
	BaseURL     *string  `json:"baseUrl" binding:"omitempty,max=255"`
	APIKey      *string  `json:"apiKey" binding:"omitempty,max=500"`
	MaxTokens   *int     `json:"maxTokens" binding:"omitempty,min=1,max=32768"`
	Temperature *float64 `json:"temperature" binding:"omitempty,min=0,max=2"`
	Enabled     bool     `json:"enabled"`
}

// TestAIRequest 测试 AI 连接。
type TestAIRequest struct {
	Provider string  `json:"provider" binding:"required,max=30"`
	Model    string  `json:"model" binding:"required,max=50"`
	BaseURL  *string `json:"baseUrl" binding:"omitempty,max=255"`
	APIKey   *string `json:"apiKey" binding:"omitempty,max=500"`
}

// TestAIResult 连接测试结果。
type TestAIResult struct {
	Success   bool   `json:"success"`
	LatencyMs int64  `json:"latencyMs"`
	Message   string `json:"message"`
}

// UploadAssetResult 资源上传结果。
type UploadAssetResult struct {
	URL string `json:"url"`
}
