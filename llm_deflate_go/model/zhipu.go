package model

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"llm-deflate-go/config"
)

// Message 消息结构
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Request 请求结构
type Request struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
}

// Response 响应结构
type Response struct {
	ID      string `json:"id"`
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Code    string `json:"code"`
	} `json:"error,omitempty"`
}

// ZhipuClient 智谱客户端
type ZhipuClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	// 速率限制
	limiters   map[string]*RateLimiter
	limitersMu sync.RWMutex
}

// RateLimiter 简单的速率限制器
type RateLimiter struct {
	tokens     chan struct{}
	refillRate time.Duration
	mu         sync.Mutex
}

func NewRateLimiter(concurrency int, rpm int) *RateLimiter {
	rl := &RateLimiter{
		tokens:     make(chan struct{}, concurrency),
		refillRate: time.Minute / time.Duration(rpm),
	}
	// 初始化令牌
	for i := 0; i < concurrency; i++ {
		rl.tokens <- struct{}{}
	}
	return rl
}

func (rl *RateLimiter) Acquire(ctx context.Context) error {
	select {
	case <-rl.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (rl *RateLimiter) Release() {
	// 延迟释放以控制速率
	go func() {
		time.Sleep(rl.refillRate)
		select {
		case rl.tokens <- struct{}{}:
		default:
		}
	}()
}

// NewZhipuClient 创建客户端
func NewZhipuClient(cfg config.ZhipuConfig, models []config.ModelConfig) *ZhipuClient {
	client := &ZhipuClient{
		apiKey:  cfg.APIKey,
		baseURL: cfg.BaseURL,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
		limiters: make(map[string]*RateLimiter),
	}

	// 为每个模型创建速率限制器
	for _, m := range models {
		// 估算 RPM = 并发数 * 30
		estimatedRPM := m.Concurrency * 30
		client.limiters[m.Name] = NewRateLimiter(m.Concurrency, estimatedRPM)
	}

	return client
}

// Generate 生成文本
func (c *ZhipuClient) Generate(ctx context.Context, model string, prompt string, maxTokens int) (string, error) {
	// 获取速率限制器
	c.limitersMu.RLock()
	limiter, ok := c.limiters[model]
	c.limitersMu.RUnlock()

	if ok {
		if err := limiter.Acquire(ctx); err != nil {
			return "", fmt.Errorf("rate limit: %w", err)
		}
		defer limiter.Release()
	}

	// 构建请求
	req := Request{
		Model: model,
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
		MaxTokens:   maxTokens,
		Temperature: 0.7,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	// 发送请求
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	var result Response
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("unmarshal response: %w", err)
	}

	if result.Error != nil {
		return "", fmt.Errorf("api error: %s", result.Error.Message)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return result.Choices[0].Message.Content, nil
}
