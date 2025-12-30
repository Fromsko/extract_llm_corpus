package model

import (
	"context"
)

// Model 模型接口
type Model interface {
	// Generate 同步生成
	Generate(ctx context.Context, messages []*Message, opts ...Option) (*Response, error)

	// GenerateStream 流式生成
	GenerateStream(ctx context.Context, messages []*Message, opts ...Option) (<-chan *Response, error)

	// Name 模型名称
	Name() string
}

// Message 消息
type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

// Role 角色
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// Response 响应
type Response struct {
	ID           string
	Content      string
	ToolCalls    []*ToolCall
	FinishReason FinishReason
	Usage        *Usage
}

// FinishReason 完成原因
type FinishReason string

const (
	FinishReasonStop      FinishReason = "stop"
	FinishReasonToolCalls FinishReason = "tool_calls"
	FinishReasonLength    FinishReason = "length"
)

// ToolCall 工具调用
type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

// Usage 使用量
type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// Option 选项
type Option func(*options)

type options struct {
	Temperature *float64
	MaxTokens   *int
	TopP        *float64
	Tools       []*Tool
}

// Tool 工具定义
type Tool struct {
	Type     string    `json:"type"`
	Function *Function `json:"function"`
}

// Function 函数定义
type Function struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// WithTemperature 设置温度
func WithTemperature(t float64) Option {
	return func(o *options) {
		o.Temperature = &t
	}
}

// WithMaxTokens 设置最大 token
func WithMaxTokens(n int) Option {
	return func(o *options) {
		o.MaxTokens = &n
	}
}

// WithTools 设置工具
func WithTools(tools ...*Tool) Option {
	return func(o *options) {
		o.Tools = tools
	}
}

// ApplyOptions 应用选项
func ApplyOptions(opts ...Option) *options {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}
	return o
}

// NewSystemMessage 创建系统消息
func NewSystemMessage(content string) *Message {
	return &Message{Role: RoleSystem, Content: content}
}

// NewUserMessage 创建用户消息
func NewUserMessage(content string) *Message {
	return &Message{Role: RoleUser, Content: content}
}

// NewAssistantMessage 创建助手消息
func NewAssistantMessage(content string) *Message {
	return &Message{Role: RoleAssistant, Content: content}
}
