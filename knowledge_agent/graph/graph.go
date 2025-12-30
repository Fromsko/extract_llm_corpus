package graph

import (
	"context"

	"knowledge-agent/agent"
	"knowledge-agent/event"
)

// State 图状态
type State map[string]any

// 常用状态键
const (
	StateKeyInput       = "input"
	StateKeyOutput      = "output"
	StateKeyMessages    = "messages"
	StateKeyError       = "error"
	StateKeyCurrentNode = "current_node"
)

// Clone 克隆状态
func (s State) Clone() State {
	clone := make(State)
	for k, v := range s {
		clone[k] = v
	}
	return clone
}

// Get 获取值
func (s State) Get(key string) (any, bool) {
	v, ok := s[key]
	return v, ok
}

// Set 设置值
func (s State) Set(key string, value any) {
	s[key] = value
}

// GetString 获取字符串
func (s State) GetString(key string) string {
	if v, ok := s[key]; ok {
		if str, ok := v.(string); ok {
			return str
		}
	}
	return ""
}

// Graph 图
type Graph struct {
	name       string
	nodes      map[string]*Node
	edges      map[string][]Edge
	entryPoint string
	endNodes   map[string]bool
}

// Node 节点
type Node struct {
	name     string
	nodeType NodeType
	handler  NodeHandler
	agent    agent.Agent
}

// NodeType 节点类型
type NodeType int

const (
	NodeTypeHandler NodeType = iota
	NodeTypeAgent
)

// NodeHandler 节点处理器
type NodeHandler func(ctx context.Context, state State) (State, error)

// Edge 边
type Edge struct {
	From      string
	To        string
	Condition ConditionFunc
}

// ConditionFunc 条件函数
type ConditionFunc func(ctx context.Context, state State) bool

// Builder 图构建器
type Builder struct {
	graph *Graph
}

// NewBuilder 创建构建器
func NewBuilder(name string) *Builder {
	return &Builder{
		graph: &Graph{
			name:     name,
			nodes:    make(map[string]*Node),
			edges:    make(map[string][]Edge),
			endNodes: make(map[string]bool),
		},
	}
}

// AddNode 添加处理器节点
func (b *Builder) AddNode(name string, handler NodeHandler) *Builder {
	b.graph.nodes[name] = &Node{
		name:     name,
		nodeType: NodeTypeHandler,
		handler:  handler,
	}
	return b
}

// AddAgentNode 添加 Agent 节点
func (b *Builder) AddAgentNode(name string, ag agent.Agent) *Builder {
	b.graph.nodes[name] = &Node{
		name:     name,
		nodeType: NodeTypeAgent,
		agent:    ag,
	}
	return b
}

// AddEdge 添加边
func (b *Builder) AddEdge(from, to string) *Builder {
	b.graph.edges[from] = append(b.graph.edges[from], Edge{From: from, To: to})
	return b
}

// AddConditionalEdge 添加条件边
func (b *Builder) AddConditionalEdge(from, to string, condition ConditionFunc) *Builder {
	b.graph.edges[from] = append(b.graph.edges[from], Edge{
		From:      from,
		To:        to,
		Condition: condition,
	})
	return b
}

// SetEntryPoint 设置入口点
func (b *Builder) SetEntryPoint(name string) *Builder {
	b.graph.entryPoint = name
	return b
}

// SetEndNode 设置结束节点
func (b *Builder) SetEndNode(name string) *Builder {
	b.graph.endNodes[name] = true
	return b
}

// Build 构建图
func (b *Builder) Build() *Graph {
	return b.graph
}

// Executor 图执行器
type Executor struct {
	graph         *Graph
	maxIterations int
}

// NewExecutor 创建执行器
func NewExecutor(graph *Graph) *Executor {
	return &Executor{
		graph:         graph,
		maxIterations: 100,
	}
}

// Execute 执行图
func (e *Executor) Execute(ctx context.Context, initialState State) (<-chan *event.Event, error) {
	eventChan := make(chan *event.Event, 100)

	go func() {
		defer close(eventChan)

		state := initialState.Clone()
		currentNode := e.graph.entryPoint
		iterations := 0

		for iterations < e.maxIterations {
			iterations++

			// 检查是否为结束节点
			if e.graph.endNodes[currentNode] {
				break
			}

			// 获取节点
			node, ok := e.graph.nodes[currentNode]
			if !ok {
				event.EmitEvent(ctx, eventChan, event.NewErrorEvent(e.graph.name, "NODE_NOT_FOUND", currentNode))
				return
			}

			// 更新当前节点
			state.Set(StateKeyCurrentNode, currentNode)

			// 发送状态事件
			event.EmitEvent(ctx, eventChan, &event.Event{
				Type:     event.TypeState,
				NodeName: currentNode,
				State:    state.Clone(),
			})

			// 执行节点
			var err error
			state, err = e.executeNode(ctx, node, state, eventChan)
			if err != nil {
				event.EmitEvent(ctx, eventChan, event.NewErrorEvent(node.name, "EXECUTE_ERROR", err.Error()))
				return
			}

			// 确定下一个节点
			nextNode := e.getNextNode(ctx, currentNode, state)
			if nextNode == "" {
				break
			}
			currentNode = nextNode
		}

		// 发送完成事件
		output, _ := state.Get(StateKeyOutput)
		event.EmitEvent(ctx, eventChan, event.NewCompletionEvent(e.graph.name, output))
	}()

	return eventChan, nil
}

// executeNode 执行节点
func (e *Executor) executeNode(ctx context.Context, node *Node, state State, eventChan chan<- *event.Event) (State, error) {
	switch node.nodeType {
	case NodeTypeHandler:
		return node.handler(ctx, state)

	case NodeTypeAgent:
		input := state.GetString(StateKeyInput)
		agentChan, err := node.agent.Run(ctx, input)
		if err != nil {
			return state, err
		}

		var lastContent string
		for ev := range agentChan {
			ev.NodeName = node.name
			event.EmitEvent(ctx, eventChan, ev)

			if ev.Type == event.TypeCompletion && ev.Completion != nil {
				if str, ok := ev.Completion.Result.(string); ok {
					lastContent = str
				}
			}
		}

		state.Set(StateKeyOutput, lastContent)
		return state, nil
	}

	return state, nil
}

// getNextNode 获取下一个节点
func (e *Executor) getNextNode(ctx context.Context, current string, state State) string {
	edges := e.graph.edges[current]

	for _, edge := range edges {
		if edge.Condition == nil || edge.Condition(ctx, state) {
			return edge.To
		}
	}

	return ""
}
