package agent

import (
	"context"

	"knowledge-agent/event"
)

// Agent 接口
type Agent interface {
	// Run 执行 Agent，返回事件流
	Run(ctx context.Context, input string, opts ...InvocationOption) (<-chan *event.Event, error)

	// Name 返回 Agent 名称
	Name() string
}

// InvocationOption 调用选项
type InvocationOption func(*invocationOptions)

type invocationOptions struct {
	InvocationID string
	State        map[string]any
	Callbacks    []Callback
}

// WithInvocationID 设置调用 ID
func WithInvocationID(id string) InvocationOption {
	return func(o *invocationOptions) {
		o.InvocationID = id
	}
}

// WithState 设置初始状态
func WithState(state map[string]any) InvocationOption {
	return func(o *invocationOptions) {
		o.State = state
	}
}

// WithCallbacks 设置回调
func WithCallbacks(callbacks ...Callback) InvocationOption {
	return func(o *invocationOptions) {
		o.Callbacks = callbacks
	}
}

// ApplyOptions 应用选项
func ApplyOptions(opts ...InvocationOption) *invocationOptions {
	o := &invocationOptions{
		State: make(map[string]any),
	}
	for _, opt := range opts {
		opt(o)
	}
	return o
}

// Callback 回调接口
type Callback interface {
	OnStart(ctx context.Context, agentName string) error
	OnEnd(ctx context.Context, agentName string, result any) error
	OnError(ctx context.Context, agentName string, err error) error
}

// BaseCallback 基础回调实现
type BaseCallback struct{}

func (c *BaseCallback) OnStart(ctx context.Context, agentName string) error            { return nil }
func (c *BaseCallback) OnEnd(ctx context.Context, agentName string, result any) error  { return nil }
func (c *BaseCallback) OnError(ctx context.Context, agentName string, err error) error { return nil }
