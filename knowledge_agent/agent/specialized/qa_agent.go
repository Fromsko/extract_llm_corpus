package specialized

import (
	"context"
	"fmt"

	"knowledge-agent/agent"
	"knowledge-agent/agent/llmagent"
	"knowledge-agent/event"
	"knowledge-agent/model"
)

// QAAgent 问答生成 Agent
type QAAgent struct {
	*llmagent.Agent
}

// NewQAAgent 创建问答 Agent
func NewQAAgent(m model.Model) *QAAgent {
	return &QAAgent{
		Agent: llmagent.New(
			llmagent.WithName("qa-agent"),
			llmagent.WithModel(m),
			llmagent.WithSystemPrompt(`你是一个资深技术专家和教育者。你的任务是创建高质量的技术问答。

要求：
1. 问题要有深度，能考察真正的理解
2. 答案要详细，包含原理解释
3. 如果适用，提供代码示例
4. 说明常见误区和最佳实践

输出格式（严格JSON）:
{
    "question": "具体的技术问题",
    "answer": "详细的解答",
    "reasoning": "核心知识点和思路",
    "code_example": "代码示例（如适用，否则为空字符串）",
    "difficulty": "easy/medium/hard",
    "tags": ["标签1", "标签2"]
}

只输出JSON，不要其他内容。`),
		),
	}
}

// GenerateQA 生成问答
func (a *QAAgent) GenerateQA(ctx context.Context, domain, topic, subtopic string) (*QASample, error) {
	prompt := fmt.Sprintf(`请为以下主题创建一个高质量的技术问答：

领域: %s
主题: %s
具体内容: %s`, domain, topic, subtopic)

	var result QASample
	if err := a.Agent.GenerateJSON(ctx, prompt, &result); err != nil {
		return nil, err
	}

	result.Domain = domain
	result.Topic = topic
	result.Subtopic = subtopic

	return &result, nil
}

// QASample 问答样本
type QASample struct {
	Domain      string   `json:"domain"`
	Topic       string   `json:"topic"`
	Subtopic    string   `json:"subtopic"`
	Question    string   `json:"question"`
	Answer      string   `json:"answer"`
	Reasoning   string   `json:"reasoning"`
	CodeExample string   `json:"code_example"`
	Difficulty  string   `json:"difficulty"`
	Tags        []string `json:"tags"`
}

// CodeAgent 代码示例 Agent
type CodeAgent struct {
	*llmagent.Agent
}

// NewCodeAgent 创建代码 Agent
func NewCodeAgent(m model.Model) *CodeAgent {
	return &CodeAgent{
		Agent: llmagent.New(
			llmagent.WithName("code-agent"),
			llmagent.WithModel(m),
			llmagent.WithSystemPrompt(`你是一个编程教育专家。你的任务是提供高质量的代码示例。

要求：
1. 代码必须完整可运行
2. 包含详细的注释
3. 说明代码的执行流程
4. 提供可能的变体和扩展

输出格式（严格JSON）:
{
    "title": "示例标题",
    "description": "功能描述",
    "language": "编程语言",
    "code": "完整代码（带注释）",
    "explanation": "代码解释",
    "variations": ["变体1", "变体2"]
}

只输出JSON。`),
		),
	}
}

// GenerateCode 生成代码示例
func (a *CodeAgent) GenerateCode(ctx context.Context, domain, topic, requirement string) (*CodeSample, error) {
	prompt := fmt.Sprintf(`请为以下需求提供代码示例：

领域: %s
主题: %s
需求: %s`, domain, topic, requirement)

	var result CodeSample
	if err := a.Agent.GenerateJSON(ctx, prompt, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CodeSample 代码样本
type CodeSample struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Language    string   `json:"language"`
	Code        string   `json:"code"`
	Explanation string   `json:"explanation"`
	Variations  []string `json:"variations"`
}

// HALAgent HAL库专家 Agent
type HALAgent struct {
	*llmagent.Agent
}

// NewHALAgent 创建 HAL Agent
func NewHALAgent(m model.Model) *HALAgent {
	return &HALAgent{
		Agent: llmagent.New(
			llmagent.WithName("hal-agent"),
			llmagent.WithModel(m),
			llmagent.WithSystemPrompt(`你是一个 STM32 HAL 库专家。你精通：
- HAL 库架构和设计理念
- 各种外设的 HAL 驱动使用
- CubeMX 配置和代码生成
- HAL 库最佳实践和常见问题

你的任务是提供关于 HAL 库的专业知识和代码示例。

输出格式（严格JSON）:
{
    "topic": "主题",
    "concept": "核心概念解释",
    "hal_functions": ["相关HAL函数列表"],
    "code_example": "完整的HAL代码示例",
    "cubemx_config": "CubeMX配置说明（如适用）",
    "common_issues": ["常见问题和解决方案"],
    "best_practices": ["最佳实践"]
}

只输出JSON。`),
		),
	}
}

// PromptAgent 提示词优化 Agent
type PromptAgent struct {
	*llmagent.Agent
}

// NewPromptAgent 创建提示词 Agent
func NewPromptAgent(m model.Model) *PromptAgent {
	return &PromptAgent{
		Agent: llmagent.New(
			llmagent.WithName("prompt-agent"),
			llmagent.WithModel(m),
			llmagent.WithSystemPrompt(`你是一个提示词工程专家。你精通：
- 提示词设计原则
- Few-shot 学习
- Chain-of-Thought 推理
- 角色设定和输出格式控制
- 提示词优化和调试

你的任务是提供关于提示词工程的专业知识。

输出格式（严格JSON）:
{
    "topic": "主题",
    "principle": "核心原则",
    "template": "提示词模板",
    "examples": ["示例1", "示例2"],
    "tips": ["技巧1", "技巧2"],
    "common_mistakes": ["常见错误"]
}

只输出JSON。`),
		),
	}
}

// Run 实现 Agent 接口
func (a *QAAgent) Run(ctx context.Context, input string, opts ...agent.InvocationOption) (<-chan *event.Event, error) {
	return a.Agent.Run(ctx, input, opts...)
}

func (a *CodeAgent) Run(ctx context.Context, input string, opts ...agent.InvocationOption) (<-chan *event.Event, error) {
	return a.Agent.Run(ctx, input, opts...)
}

func (a *HALAgent) Run(ctx context.Context, input string, opts ...agent.InvocationOption) (<-chan *event.Event, error) {
	return a.Agent.Run(ctx, input, opts...)
}

func (a *PromptAgent) Run(ctx context.Context, input string, opts ...agent.InvocationOption) (<-chan *event.Event, error) {
	return a.Agent.Run(ctx, input, opts...)
}
