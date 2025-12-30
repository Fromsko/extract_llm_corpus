package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileWriter 文件写入工具
type FileWriter struct {
	baseDir string
}

// NewFileWriter 创建文件写入工具
func NewFileWriter(baseDir string) *FileWriter {
	return &FileWriter{baseDir: baseDir}
}

func (t *FileWriter) Name() string {
	return "file_writer"
}

func (t *FileWriter) Description() string {
	return "将内容写入文件，支持 JSONL 和 Markdown 格式"
}

func (t *FileWriter) InputSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "文件路径（相对于 baseDir）",
			},
			"content": map[string]any{
				"type":        "string",
				"description": "要写入的内容",
			},
			"format": map[string]any{
				"type":        "string",
				"enum":        []string{"jsonl", "markdown", "text"},
				"description": "文件格式",
			},
			"append": map[string]any{
				"type":        "boolean",
				"description": "是否追加模式",
			},
		},
		"required": []string{"path", "content"},
	}
}

func (t *FileWriter) Run(ctx context.Context, input string) (string, error) {
	var args struct {
		Path    string `json:"path"`
		Content string `json:"content"`
		Format  string `json:"format"`
		Append  bool   `json:"append"`
	}

	if err := json.Unmarshal([]byte(input), &args); err != nil {
		return "", fmt.Errorf("parse input: %w", err)
	}

	// 构建完整路径
	fullPath := filepath.Join(t.baseDir, args.Path)

	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("create directory: %w", err)
	}

	// 打开文件
	flag := os.O_CREATE | os.O_WRONLY
	if args.Append {
		flag |= os.O_APPEND
	} else {
		flag |= os.O_TRUNC
	}

	file, err := os.OpenFile(fullPath, flag, 0644)
	if err != nil {
		return "", fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	// 写入内容
	content := args.Content
	if args.Format == "jsonl" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}

	if _, err := file.WriteString(content); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}

	return fmt.Sprintf("Successfully wrote to %s", fullPath), nil
}

// MarkdownGenerator Markdown 生成工具
type MarkdownGenerator struct{}

func NewMarkdownGenerator() *MarkdownGenerator {
	return &MarkdownGenerator{}
}

func (t *MarkdownGenerator) Name() string {
	return "markdown_generator"
}

func (t *MarkdownGenerator) Description() string {
	return "将知识样本转换为 Markdown 格式"
}

func (t *MarkdownGenerator) InputSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title": map[string]any{
				"type":        "string",
				"description": "文档标题",
			},
			"samples": map[string]any{
				"type":        "array",
				"description": "知识样本列表",
			},
		},
		"required": []string{"title", "samples"},
	}
}

func (t *MarkdownGenerator) Run(ctx context.Context, input string) (string, error) {
	var args struct {
		Title   string `json:"title"`
		Samples []struct {
			Question    string   `json:"question"`
			Answer      string   `json:"answer"`
			CodeExample string   `json:"code_example"`
			Tags        []string `json:"tags"`
		} `json:"samples"`
	}

	if err := json.Unmarshal([]byte(input), &args); err != nil {
		return "", fmt.Errorf("parse input: %w", err)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s\n\n", args.Title))

	for i, sample := range args.Samples {
		sb.WriteString(fmt.Sprintf("## %d. %s\n\n", i+1, sample.Question))
		sb.WriteString(sample.Answer)
		sb.WriteString("\n\n")

		if sample.CodeExample != "" {
			sb.WriteString("### 代码示例\n\n")
			sb.WriteString("```\n")
			sb.WriteString(sample.CodeExample)
			sb.WriteString("\n```\n\n")
		}

		if len(sample.Tags) > 0 {
			sb.WriteString("**标签**: ")
			sb.WriteString(strings.Join(sample.Tags, ", "))
			sb.WriteString("\n\n")
		}

		sb.WriteString("---\n\n")
	}

	return sb.String(), nil
}
