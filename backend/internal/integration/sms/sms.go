// Package sms 定义短信发送抽象，并提供 mock 与阿里云适配器骨架。
package sms

import (
	"context"
	"fmt"
	"log/slog"

	"yunshu/backend/internal/common/errs"
)

// Sender 发送短信验证码。
type Sender interface {
	SendCode(ctx context.Context, phone, code string) error
}

// Config 是短信配置。
type Config struct {
	Provider        string
	AccessKeyID     string
	AccessKeySecret string
	SignName        string
	TemplateCode    string
}

// New 按配置构造 Sender。
func New(cfg Config, log *slog.Logger) Sender {
	switch cfg.Provider {
	case "aliyun":
		return &Aliyun{cfg: cfg}
	default:
		return &Mock{log: log}
	}
}

// Mock 在开发环境把验证码写入日志，不真正发送。
type Mock struct {
	log *slog.Logger
}

// SendCode 实现 Sender。
func (m *Mock) SendCode(_ context.Context, phone, code string) error {
	m.log.Info("sms mock send", "phone", maskPhone(phone), "code", code)
	return nil
}

// Aliyun 是阿里云短信适配器骨架；接入时补充签名与 OpenAPI 调用。
type Aliyun struct {
	cfg Config
}

// SendCode 实现 Sender。
func (a *Aliyun) SendCode(_ context.Context, _ string, _ string) error {
	if a.cfg.AccessKeyID == "" || a.cfg.AccessKeySecret == "" {
		return errs.ErrSMSUnavailable.WithMessage("短信服务未配置")
	}
	// TODO(下一个迭代): 调用阿里云 Dysmsapi SendSms，补充签名与重试。
	return errs.ErrSMSUnavailable.WithMessage("阿里云短信适配器尚未实现")
}

func maskPhone(phone string) string {
	if len(phone) < 7 {
		return "***"
	}
	return fmt.Sprintf("%s****%s", phone[:3], phone[len(phone)-4:])
}
