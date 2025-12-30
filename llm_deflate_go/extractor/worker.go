package extractor

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"llm-deflate-go/config"
	"llm-deflate-go/model"

	"github.com/google/uuid"
)

// Worker 工作协程
type Worker struct {
	id       int
	client   *model.ZhipuClient
	cfg      *config.ExtractConfig
	modelCfg config.ModelConfig
}

func NewWorker(id int, client *model.ZhipuClient, cfg *config.ExtractConfig, modelCfg config.ModelConfig) *Worker {
	return &Worker{
		id:       id,
		client:   client,
		cfg:      cfg,
		modelCfg: modelCfg,
	}
}

// ProcessTask 处理单个任务
func (w *Worker) ProcessTask(ctx context.Context, task Task) (*Sample, error) {
	var prompt string
	var sampleType string

	switch task.TaskType {
	case TaskTypeQA:
		prompt = w.buildQAPrompt(task)
		sampleType = "qa"
	case TaskTypeSummary:
		prompt = w.buildSummaryPrompt(task)
		sampleType = "summary"
	case TaskTypeExample:
		prompt = w.buildExamplePrompt(task)
		sampleType = "example"
	case TaskTypePractice:
		prompt = w.buildPracticePrompt(task)
		sampleType = "practice"
	default:
		prompt = w.buildQAPrompt(task)
		sampleType = "qa"
	}

	// 调用 API
	response, err := w.client.Generate(ctx, w.modelCfg.Name, prompt, w.cfg.MaxTokens)
	if err != nil {
		return nil, fmt.Errorf("generate failed: %w", err)
	}

	// 解析响应
	sample := w.parseResponse(response, task, sampleType)
	return sample, nil
}

func (w *Worker) buildQAPrompt(task Task) string {
	return fmt.Sprintf(`你是一个资深技术专家和教育者。请基于以下主题创建一个高质量的技术问答。

领域: %s
分类: %s
主题: %s
具体内容: %s

请生成一个深入的技术问题和详细解答。要求：
1. 问题要有深度，能考察真正的理解
2. 答案要详细，包含原理解释
3. 如果适用，提供代码示例
4. 说明常见误区和最佳实践

输出格式（严格JSON）:
{
    "question": "具体的技术问题",
    "answer": "详细的解答",
    "reasoning": "核心知识点和思路",
    "code_example": "代码示例（如适用）",
    "difficulty": "easy/medium/hard",
    "tags": ["标签1", "标签2"]
}

只输出JSON。`, task.Domain, task.Category, task.Topic, task.Subtopic)
}

func (w *Worker) buildSummaryPrompt(task Task) string {
	return fmt.Sprintf(`你是一个技术文档专家。请为以下主题编写一份知识总结。

领域: %s
分类: %s
主题: %s
具体内容: %s

请编写一份结构化的知识总结，包含：
1. 核心概念定义
2. 关键知识点（至少5个）
3. 常见应用场景
4. 注意事项和最佳实践
5. 相关知识点链接

输出格式（严格JSON）:
{
    "question": "关于[主题]的知识总结",
    "answer": "详细的知识总结内容（使用Markdown格式）",
    "reasoning": "学习这个主题的重要性",
    "tags": ["标签1", "标签2"]
}

只输出JSON。`, task.Domain, task.Category, task.Topic, task.Subtopic)
}

func (w *Worker) buildExamplePrompt(task Task) string {
	return fmt.Sprintf(`你是一个编程教育专家。请为以下主题提供实用的代码示例。

领域: %s
分类: %s
主题: %s
具体内容: %s

请提供：
1. 一个完整可运行的代码示例
2. 详细的代码注释
3. 代码的执行流程说明
4. 可能的变体和扩展

输出格式（严格JSON）:
{
    "question": "如何实现[具体功能]",
    "answer": "实现思路和步骤说明",
    "code_example": "完整的代码示例（带注释）",
    "reasoning": "代码设计的考量",
    "tags": ["标签1", "标签2"]
}

只输出JSON。`, task.Domain, task.Category, task.Topic, task.Subtopic)
}

func (w *Worker) buildPracticePrompt(task Task) string {
	return fmt.Sprintf(`你是一个技术面试官和教育专家。请为以下主题设计一个实践练习。

领域: %s
分类: %s
主题: %s
具体内容: %s

请设计：
1. 一个有挑战性的实践题目
2. 题目的详细要求
3. 参考解答
4. 评分标准
5. 进阶挑战（可选）

输出格式（严格JSON）:
{
    "question": "实践题目描述",
    "answer": "参考解答和评分标准",
    "code_example": "参考代码实现",
    "reasoning": "题目考察的知识点",
    "difficulty": "easy/medium/hard",
    "tags": ["标签1", "标签2"]
}

只输出JSON。`, task.Domain, task.Category, task.Topic, task.Subtopic)
}

// ExpandSubtopics 扩展子主题
func (w *Worker) ExpandSubtopics(ctx context.Context, domain, topic, description string) ([]Subtopic, error) {
	prompt := fmt.Sprintf(`你是一个%s领域专家。请为以下主题生成%d个具体的子主题。

领域: %s
主题: %s
描述: %s

要求:
1. 子主题要具体、可操作、有学习价值
2. 覆盖该领域的核心知识点
3. 从基础到进阶排序
4. 每个子主题一行，格式: 子主题名称 | 简短描述

只输出子主题列表。`, domain, w.cfg.MaxSubtopics, domain, topic, description)

	response, err := w.client.Generate(ctx, w.modelCfg.Name, prompt, 1024)
	if err != nil {
		return nil, fmt.Errorf("expand subtopics failed: %w", err)
	}

	return w.parseSubtopics(response), nil
}

func (w *Worker) parseResponse(response string, task Task, sampleType string) *Sample {
	sample := &Sample{
		ID:          uuid.New().String(),
		Domain:      task.Domain,
		Category:    task.Category,
		Topic:       task.Topic,
		Subtopic:    task.Subtopic,
		Type:        sampleType,
		Model:       w.modelCfg.Name,
		ExtractedAt: time.Now(),
	}

	// 尝试解析 JSON
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}") + 1

	if start != -1 && end > start {
		jsonStr := response[start:end]
		var data struct {
			Question    string   `json:"question"`
			Answer      string   `json:"answer"`
			Reasoning   string   `json:"reasoning"`
			CodeExample string   `json:"code_example"`
			Difficulty  string   `json:"difficulty"`
			Tags        []string `json:"tags"`
		}

		if err := json.Unmarshal([]byte(jsonStr), &data); err == nil {
			sample.Question = data.Question
			sample.Answer = data.Answer
			sample.Reasoning = data.Reasoning
			sample.CodeExample = data.CodeExample
			sample.Difficulty = data.Difficulty
			sample.Tags = data.Tags
			return sample
		}
	}

	// 解析失败，保存原始响应
	sample.Question = fmt.Sprintf("关于%s的%s", task.Subtopic, sampleType)
	sample.Answer = response
	sample.Difficulty = "medium"
	sample.Tags = []string{task.Domain, task.Topic}
	sample.ParseFailed = true

	return sample
}

func (w *Worker) parseSubtopics(response string) []Subtopic {
	var subtopics []Subtopic

	for _, line := range strings.Split(response, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 清理序号
		for _, prefix := range []string{"- ", "* ", "1.", "2.", "3.", "4.", "5.", "6.", "7.", "8.", "9.", "10.", "11.", "12."} {
			if strings.HasPrefix(line, prefix) {
				line = strings.TrimPrefix(line, prefix)
				line = strings.TrimSpace(line)
				break
			}
		}

		var name, desc string
		if strings.Contains(line, "|") {
			parts := strings.SplitN(line, "|", 2)
			name = strings.TrimSpace(parts[0])
			if len(parts) > 1 {
				desc = strings.TrimSpace(parts[1])
			} else {
				desc = name
			}
		} else if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			name = strings.TrimSpace(parts[0])
			if len(parts) > 1 {
				desc = strings.TrimSpace(parts[1])
			} else {
				desc = name
			}
		} else {
			name = line
			desc = line
		}

		if name != "" && len(name) < 50 {
			subtopics = append(subtopics, Subtopic{Name: name, Description: desc})
		}
	}

	return subtopics
}
