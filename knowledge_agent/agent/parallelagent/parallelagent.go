package parallelagent

import (
	"context"
	"sync"

	"knowledge-agent/agent"
	"knowledge-agent/event"
)

// Agent 并行 Agent
type Agent struct {
	name   string
	agents []agent.Agent
	merger ResultMerger
}

// ResultMerger 结果合并器
type ResultMerger func(results []any) any

// Option 选项
type Option func(*Agent)

// WithName 设置名称
func WithName(name string) Option {
	return func(a *Agent) {
		a.name = name
	}
}

// WithAgents 设置子 Agent
func WithAgents(agents ...agent.Agent) Option {
	return func(a *Agent) {
		a.agents = agents
	}
}

// WithMerger 设置合并器
func WithMerger(merger ResultMerger) Option {
	return func(a *Agent) {
		a.merger = merger
	}
}

// New 创建并行 Agent
func New(opts ...Option) *Agent {
	a := &Agent{
		name: "parallel-agent",
		merger: func(results []any) any {
			return results
		},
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

// Run 并行执行所有子 Agent
func (a *Agent) Run(ctx context.Context, input string, opts ...agent.InvocationOption) (<-chan *event.Event, error) {
	eventChan := make(chan *event.Event, 100)

	go func() {
		defer close(eventChan)

		var wg sync.WaitGroup
		results := make([]any, len(a.agents))
		resultsMu := sync.Mutex{}

		for i, ag := range a.agents {
			wg.Add(1)
			go func(idx int, subAgent agent.Agent) {
				defer wg.Done()

				subChan, err := subAgent.Run(ctx, input, opts...)
				if err != nil {
					event.EmitEvent(ctx, eventChan, event.NewErrorEvent(subAgent.Name(), "RUN_ERROR", err.Error()))
					return
				}

				var lastResult any
				for ev := range subChan {
					// 添加来源标识
					ev.AgentName = subAgent.Name()
					event.EmitEvent(ctx, eventChan, ev)

					if ev.Type == event.TypeCompletion && ev.Completion != nil {
						lastResult = ev.Completion.Result
					}
				}

				resultsMu.Lock()
				results[idx] = lastResult
				resultsMu.Unlock()
			}(i, ag)
		}

		wg.Wait()

		// 合并结果
		merged := a.merger(results)
		event.EmitEvent(ctx, eventChan, event.NewCompletionEvent(a.name, merged))
	}()

	return eventChan, nil
}

// RunWithInputs 使用不同输入并行执行
func (a *Agent) RunWithInputs(ctx context.Context, inputs []string, opts ...agent.InvocationOption) (<-chan *event.Event, error) {
	eventChan := make(chan *event.Event, 100)

	go func() {
		defer close(eventChan)

		if len(inputs) != len(a.agents) {
			event.EmitEvent(ctx, eventChan, event.NewErrorEvent(a.name, "INPUT_MISMATCH", "inputs count != agents count"))
			return
		}

		var wg sync.WaitGroup
		results := make([]any, len(a.agents))
		resultsMu := sync.Mutex{}

		for i, ag := range a.agents {
			wg.Add(1)
			go func(idx int, subAgent agent.Agent, input string) {
				defer wg.Done()

				subChan, err := subAgent.Run(ctx, input, opts...)
				if err != nil {
					return
				}

				var lastResult any
				for ev := range subChan {
					ev.AgentName = subAgent.Name()
					event.EmitEvent(ctx, eventChan, ev)

					if ev.Type == event.TypeCompletion && ev.Completion != nil {
						lastResult = ev.Completion.Result
					}
				}

				resultsMu.Lock()
				results[idx] = lastResult
				resultsMu.Unlock()
			}(i, ag, inputs[i])
		}

		wg.Wait()

		merged := a.merger(results)
		event.EmitEvent(ctx, eventChan, event.NewCompletionEvent(a.name, merged))
	}()

	return eventChan, nil
}
