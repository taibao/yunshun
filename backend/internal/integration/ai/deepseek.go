package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"yunshu/backend/internal/common/errs"
)

// DeepSeek 通过 OpenAI 兼容协议接入 DeepSeek。
type DeepSeek struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

// NewDeepSeek 构造 DeepSeek 客户端。
func NewDeepSeek(cfg Config) *DeepSeek {
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = "https://api.deepseek.com"
	}
	return &DeepSeek{
		baseURL:    base,
		apiKey:     cfg.APIKey,
		model:      cfg.Model,
		httpClient: &http.Client{Timeout: timeout},
	}
}

type chatRequest struct {
	Model          string          `json:"model"`
	Messages       []chatMessage   `json:"messages"`
	Temperature    float64         `json:"temperature,omitempty"`
	MaxTokens      int             `json:"max_tokens,omitempty"`
	Stream         bool            `json:"stream,omitempty"`
	ResponseFormat *responseFormat `json:"response_format,omitempty"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
		Delta   chatMessage `json:"delta"`
	} `json:"choices"`
}

// Model 返回模型标识。
func (d *DeepSeek) Model() string { return d.model }

// Chat 发起非流式对话。
func (d *DeepSeek) Chat(ctx context.Context, messages []Message, opts ChatOptions) (string, error) {
	body, err := d.do(ctx, messages, opts, false)
	if err != nil {
		return "", err
	}
	defer func() { _ = body.Close() }()

	var resp chatResponse
	if err := json.NewDecoder(body).Decode(&resp); err != nil {
		return "", errs.ErrAIUnavailable.Wrap(fmt.Errorf("decode response: %w", err))
	}
	if len(resp.Choices) == 0 {
		return "", errs.ErrAIUnavailable.Wrap(fmt.Errorf("empty choices"))
	}
	return resp.Choices[0].Message.Content, nil
}

// ChatStream 发起流式对话。
func (d *DeepSeek) ChatStream(ctx context.Context, messages []Message, opts ChatOptions, onDelta func(string) error) error {
	body, err := d.do(ctx, messages, opts, true)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()

	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return nil
		}
		var chunk chatResponse
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return errs.ErrAIUnavailable.Wrap(fmt.Errorf("decode stream chunk: %w", err))
		}
		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			if err := onDelta(chunk.Choices[0].Delta.Content); err != nil {
				return err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return errs.ErrAIUnavailable.Wrap(err)
	}
	return nil
}

func (d *DeepSeek) do(ctx context.Context, messages []Message, opts ChatOptions, stream bool) (io.ReadCloser, error) {
	if d.apiKey == "" {
		return nil, errs.ErrAIUnavailable.WithMessage("AI 服务未配置 API Key")
	}

	payload := chatRequest{
		Model:       d.model,
		Messages:    make([]chatMessage, 0, len(messages)),
		Temperature: opts.Temperature,
		MaxTokens:   opts.MaxTokens,
		Stream:      stream,
	}
	for _, m := range messages {
		payload.Messages = append(payload.Messages, chatMessage{Role: string(m.Role), Content: m.Content})
	}
	if opts.JSONMode {
		payload.ResponseFormat = &responseFormat{Type: "json_object"}
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.baseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+d.apiKey)
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	}

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, errs.ErrAIUnavailable.Wrap(err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer func() { _ = resp.Body.Close() }()
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, errs.ErrAIUnavailable.Wrap(fmt.Errorf("upstream status %d: %s", resp.StatusCode, strings.TrimSpace(string(msg))))
	}
	return resp.Body, nil
}
