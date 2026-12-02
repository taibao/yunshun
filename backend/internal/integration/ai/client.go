// Package ai 定义大模型统一抽象，业务层只依赖 Client 接口。
package ai

import "context"

// Role 消息角色。
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message 是一条对话消息。
type Message struct {
	Role    Role
	Content string
}

// ChatOptions 控制单次调用。
type ChatOptions struct {
	Temperature float64
	MaxTokens   int
	JSONMode    bool // 要求模型返回 JSON
}

// Client 是大模型客户端抽象。
type Client interface {
	// Chat 返回完整回复。
	Chat(ctx context.Context, messages []Message, opts ChatOptions) (string, error)
	// ChatStream 逐段回调增量文本，回调返回错误时终止。
	ChatStream(ctx context.Context, messages []Message, opts ChatOptions, onDelta func(delta string) error) error
	// Model 返回当前模型标识，用于报告审计。
	Model() string
}

// New 按配置构造厂商客户端。
func New(cfg Config) Client {
	switch cfg.Provider {
	case "", "deepseek":
		return NewDeepSeek(cfg)
	default:
		return NewDeepSeek(cfg)
	}
}

// Config 是 AI 配置。
type Config struct {
	Provider       string
	BaseURL        string
	APIKey         string
	Model          string
	TimeoutSeconds int
}
