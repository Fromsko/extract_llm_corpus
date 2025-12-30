package llmagent

import (
	"context"
	"encoding/json"
	"fmt"

	"knowledge-agent/agent"
	"knowledge-agent/event"
	"knowledge-agent/model"
	"knowledge-agent/tool"
)

// Agent LLM Agent
type Agent struct {
	name         string
	model        model.Model
	systemPrompt string
	tools        []tool.Tool
	maxIter      int
}

// Option 选项
type Option func(*Agent)

// WithName 设置名称
func WithName(name string) Option {
	return func(a *Agent) {
		a.name = name
	}
}

// WithModel 设置模型
func WithModel(m model.Model) Option {
	return func(a *Agent) {
		a.model = m
	}
}

// WithSystemPrompt 设置系统提示
func WithSystemPrompt(prompt string) Option {
	return func(a *Agent) {
		a.systemPrompt = prompt
	}
}

// WithTools 设置工具
func WithTools(tools ...tool.Tool) Option {
	return func(a *Agent) {
		a.tools = tools
	}
}

// WithMaxIterations 设置最大迭代次数
func WithMaxIterations(n int) Option {
	return func(a *Agent) {
		a.maxIter = n
	}
}

// New 创建 Agent
func New(opts ...Option) *Agent {
	a := &Agent{
		name:    "llm-agent",
		maxIter: 10,
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// Name 返回名称
func (a *Agent) Name() string {
	return a.name
}

// Run 执行
func (a *Agent) Run(ctx context.Context, input string, opts ...agent.InvocationOption) (<-chan *event.Event, error) {
	eventChan := make(chan *event.Event, 100)

	go func() {
		defer close(eventChan)

		// 构建消息
		messages := []*model.Message{}
		if a.systemPrompt != "" {
			messages = append(messages, model.NewSystemMessage(a.systemPrompt))
		}
		messages = append(messages, model.NewUserMessage(input))

		// 构建工具定义
		var modelTools []*model.Tool
		toolMap := make(map[string]tool.Tool)
		for _, t := range a.tools {
			modelTools = append(modelTools, &model.Tool{
				Type: "function",
				Function: &model.Function{
					Name:        t.Name(),
					Description: t.Description(),
					Parameters:  t.InputSchema(),
				},
			})
			toolMap[t.Name()] = t
		}

		// 迭代执行
		for i := 0; i < a.maxIter; i++ {
			// 调用模型
			var modelOpts []model.Option
			if len(modelTools) > 0 {
				modelOpts = append(modelOpts, model.WithTools(modelTools...))
			}

			resp, err := a.model.Generate(ctx, messages, modelOpts...)
			if err != nil {
				event.EmitEvent(ctx, eventChan, event.NewErrorEvent(a.name, "MODEL_ERROR", err.Error()))
				return
			}

			// 发送响应事件
			event.EmitEvent(ctx, eventChan, event.NewResponseEvent(a.name, resp.Content))

			// 检查是否有工具调用
			if len(resp.ToolCalls) == 0 {
				// 完成
				event.EmitEvent(ctx, eventChan, event.NewCompletionEvent(a.name, resp.Content))
				return
			}

			// 执行工具调用
			messages = append(messages, model.NewAssistantMessage(resp.Content))

			for _, tc := range resp.ToolCalls {
				t, ok := toolMap[tc.Name]
				if !ok {
					continue
				}

				// 发送工具调用事件
				event.EmitEvent(ctx, eventChan, &event.Event{
					Type:      event.TypeToolCall,
					AgentName: a.name,
					ToolCall: &event.ToolCall{
						ID:   tc.ID,
						Name: tc.Name,
					},
				})

				// 执行工具
				result, err := t.Run(ctx, tc.Arguments)
				if err != nil {
					result = fmt.Sprintf("Error: %v", err)
				}

				// 发送工具结果事件
				event.EmitEvent(ctx, eventChan, &event.Event{
					Type:      event.TypeToolResult,
					AgentName: a.name,
					ToolResult: &event.ToolResult{
						ToolCallID: tc.ID,
						Content:    result,
					},
				})

				// 添加工具结果到消息
				messages = append(messages, &model.Message{
					Role:    model.RoleTool,
					Content: result,
				})
			}
		}

		// 达到最大迭代
		event.EmitEvent(ctx, eventChan, event.NewErrorEvent(a.name, "MAX_ITER", "reached maximum iterations"))
	}()

	return eventChan, nil
}

// SimpleGenerate 简单生成（不使用工具）
func (a *Agent) SimpleGenerate(ctx context.Context, prompt string) (string, error) {
	messages := []*model.Message{}
	if a.systemPrompt != "" {
		messages = append(messages, model.NewSystemMessage(a.systemPrompt))
	}
	messages = append(messages, model.NewUserMessage(prompt))

	resp, err := a.model.Generate(ctx, messages)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

// GenerateJSON 生成 JSON
func (a *Agent) GenerateJSON(ctx context.Context, prompt string, result any) error {
	content, err := a.SimpleGenerate(ctx, prompt)
	if err != nil {
		return err
	}

	// 尝试提取 JSON
	start := -1
	end := -1
	for i, c := range content {
		if c == '{' && start == -1 {
			start = i
		}
		if c == '}' {
			end = i + 1
		}
	}

	if start != -1 && end > start {
		content = content[start:end]
	}

	return json.Unmarshal([]byte(content), result)
}
