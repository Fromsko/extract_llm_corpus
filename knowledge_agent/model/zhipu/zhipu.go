package zhipu

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"knowledge-agent/model"
)

// Model 智谱模型
type Model struct {
	name       string
	apiKey     string
	baseURL    string
	httpClient *http.Client

	// 速率限制
	limiter *RateLimiter
}

// Option 选项
type Option func(*Model)

// WithAPIKey 设置 API Key
func WithAPIKey(key string) Option {
	return func(m *Model) {
		m.apiKey = key
	}
}

// WithBaseURL 设置 Base URL
func WithBaseURL(url string) Option {
	return func(m *Model) {
		m.baseURL = url
	}
}

// WithConcurrency 设置并发数
func WithConcurrency(n int) Option {
	return func(m *Model) {
		m.limiter = NewRateLimiter(n)
	}
}

// New 创建模型
func New(name string, opts ...Option) *Model {
	m := &Model{
		name:    name,
		baseURL: "https://open.bigmodel.cn/api/paas/v4/chat/completions",
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
		limiter: NewRateLimiter(50), // 默认50并发
	}

	for _, opt := range opts {
		opt(m)
	}

	return m
}

// Name 返回模型名称
func (m *Model) Name() string {
	return m.name
}

// Generate 生成
func (m *Model) Generate(ctx context.Context, messages []*model.Message, opts ...model.Option) (*model.Response, error) {
	// 获取令牌
	if err := m.limiter.Acquire(ctx); err != nil {
		return nil, fmt.Errorf("rate limit: %w", err)
	}
	defer m.limiter.Release()

	// 构建请求
	reqBody := map[string]any{
		"model":    m.name,
		"messages": messages,
	}

	options := model.ApplyOptions(opts...)
	if options.Temperature != nil {
		reqBody["temperature"] = *options.Temperature
	}
	if options.MaxTokens != nil {
		reqBody["max_tokens"] = *options.MaxTokens
	}
	if len(options.Tools) > 0 {
		reqBody["tools"] = options.Tools
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	// 发送请求
	req, err := http.NewRequestWithContext(ctx, "POST", m.baseURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+m.apiKey)

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	// 解析响应
	var result apiResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if result.Error != nil {
		return nil, fmt.Errorf("api error: %s", result.Error.Message)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	// 转换响应
	choice := result.Choices[0]
	response := &model.Response{
		ID:           result.ID,
		Content:      choice.Message.Content,
		FinishReason: model.FinishReason(choice.FinishReason),
	}

	if result.Usage != nil {
		response.Usage = &model.Usage{
			PromptTokens:     result.Usage.PromptTokens,
			CompletionTokens: result.Usage.CompletionTokens,
			TotalTokens:      result.Usage.TotalTokens,
		}
	}

	// 处理工具调用
	if len(choice.Message.ToolCalls) > 0 {
		response.FinishReason = model.FinishReasonToolCalls
		for _, tc := range choice.Message.ToolCalls {
			response.ToolCalls = append(response.ToolCalls, &model.ToolCall{
				ID:        tc.ID,
				Name:      tc.Function.Name,
				Arguments: tc.Function.Arguments,
			})
		}
	}

	return response, nil
}

// GenerateStream 流式生成（简化实现，直接调用同步方法）
func (m *Model) GenerateStream(ctx context.Context, messages []*model.Message, opts ...model.Option) (<-chan *model.Response, error) {
	ch := make(chan *model.Response, 1)

	go func() {
		defer close(ch)
		resp, err := m.Generate(ctx, messages, opts...)
		if err != nil {
			return
		}
		ch <- resp
	}()

	return ch, nil
}

// API 响应结构
type apiResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Message struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Code    string `json:"code"`
	} `json:"error"`
}

// RateLimiter 速率限制器
type RateLimiter struct {
	tokens chan struct{}
	mu     sync.Mutex
}

// NewRateLimiter 创建速率限制器
func NewRateLimiter(concurrency int) *RateLimiter {
	rl := &RateLimiter{
		tokens: make(chan struct{}, concurrency),
	}
	for i := 0; i < concurrency; i++ {
		rl.tokens <- struct{}{}
	}
	return rl
}

// Acquire 获取令牌
func (rl *RateLimiter) Acquire(ctx context.Context) error {
	select {
	case <-rl.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Release 释放令牌
func (rl *RateLimiter) Release() {
	select {
	case rl.tokens <- struct{}{}:
	default:
	}
}
