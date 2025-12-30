package event

import (
	"context"
	"time"
)

// Type 事件类型
type Type string

const (
	TypeResponse   Type = "response"    // LLM 响应
	TypeError      Type = "error"       // 错误
	TypeToolCall   Type = "tool_call"   // 工具调用
	TypeToolResult Type = "tool_result" // 工具结果
	TypeCompletion Type = "completion"  // 完成
	TypeProgress   Type = "progress"    // 进度更新
	TypeState      Type = "state"       // 状态变更
)

// Event 事件
type Event struct {
	ID        string
	Type      Type
	Timestamp time.Time
	AgentName string
	NodeName  string

	// 内容
	Response   *Response
	ToolCall   *ToolCall
	ToolResult *ToolResult
	Error      *Error
	Completion *Completion
	Progress   *Progress
	State      map[string]any
}

// Response LLM 响应
type Response struct {
	Content      string
	ToolCalls    []*ToolCall
	FinishReason string
	Usage        *Usage
}

// Usage Token 使用量
type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// ToolCall 工具调用
type ToolCall struct {
	ID        string
	Name      string
	Arguments map[string]any
}

// ToolResult 工具结果
type ToolResult struct {
	ToolCallID string
	Content    string
	Error      string
}

// Error 错误
type Error struct {
	Code    string
	Message string
}

// Completion 完成
type Completion struct {
	Result  any
	Summary string
}

// Progress 进度
type Progress struct {
	Current int
	Total   int
	Message string
}

// EmitEvent 发送事件到通道
func EmitEvent(ctx context.Context, ch chan<- *Event, event *Event) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	select {
	case ch <- event:
	case <-ctx.Done():
	}
}

// NewResponseEvent 创建响应事件
func NewResponseEvent(agentName, content string) *Event {
	return &Event{
		Type:      TypeResponse,
		AgentName: agentName,
		Response: &Response{
			Content: content,
		},
	}
}

// NewErrorEvent 创建错误事件
func NewErrorEvent(agentName, code, message string) *Event {
	return &Event{
		Type:      TypeError,
		AgentName: agentName,
		Error: &Error{
			Code:    code,
			Message: message,
		},
	}
}

// NewProgressEvent 创建进度事件
func NewProgressEvent(agentName string, current, total int, message string) *Event {
	return &Event{
		Type:      TypeProgress,
		AgentName: agentName,
		Progress: &Progress{
			Current: current,
			Total:   total,
			Message: message,
		},
	}
}

// NewCompletionEvent 创建完成事件
func NewCompletionEvent(agentName string, result any) *Event {
	return &Event{
		Type:      TypeCompletion,
		AgentName: agentName,
		Completion: &Completion{
			Result: result,
		},
	}
}
