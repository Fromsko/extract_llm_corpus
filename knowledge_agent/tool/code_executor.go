package tool

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// CodeExecutor 代码执行工具
type CodeExecutor struct {
	workDir string
	timeout time.Duration
}

// NewCodeExecutor 创建代码执行工具
func NewCodeExecutor(workDir string) *CodeExecutor {
	return &CodeExecutor{
		workDir: workDir,
		timeout: 30 * time.Second,
	}
}

func (t *CodeExecutor) Name() string {
	return "code_executor"
}

func (t *CodeExecutor) Description() string {
	return "执行代码片段并返回结果，支持 Python、Go、JavaScript"
}

func (t *CodeExecutor) InputSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"language": map[string]any{
				"type":        "string",
				"enum":        []string{"python", "go", "javascript", "bash"},
				"description": "编程语言",
			},
			"code": map[string]any{
				"type":        "string",
				"description": "要执行的代码",
			},
		},
		"required": []string{"language", "code"},
	}
}

func (t *CodeExecutor) Run(ctx context.Context, input string) (string, error) {
	var args struct {
		Language string `json:"language"`
		Code     string `json:"code"`
	}

	if err := json.Unmarshal([]byte(input), &args); err != nil {
		return "", fmt.Errorf("parse input: %w", err)
	}

	// 创建临时文件
	var ext string
	var cmd *exec.Cmd

	switch args.Language {
	case "python":
		ext = ".py"
	case "go":
		ext = ".go"
	case "javascript":
		ext = ".js"
	case "bash":
		ext = ".sh"
	default:
		return "", fmt.Errorf("unsupported language: %s", args.Language)
	}

	// 写入临时文件
	tmpFile := filepath.Join(t.workDir, fmt.Sprintf("temp_%d%s", time.Now().UnixNano(), ext))
	if err := os.WriteFile(tmpFile, []byte(args.Code), 0644); err != nil {
		return "", fmt.Errorf("write temp file: %w", err)
	}
	defer os.Remove(tmpFile)

	// 构建命令
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()

	switch args.Language {
	case "python":
		cmd = exec.CommandContext(ctx, "python", tmpFile)
	case "go":
		cmd = exec.CommandContext(ctx, "go", "run", tmpFile)
	case "javascript":
		cmd = exec.CommandContext(ctx, "node", tmpFile)
	case "bash":
		cmd = exec.CommandContext(ctx, "bash", tmpFile)
	}

	// 执行
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	// 构建结果
	var result strings.Builder
	if stdout.Len() > 0 {
		result.WriteString("Output:\n")
		result.WriteString(stdout.String())
	}
	if stderr.Len() > 0 {
		result.WriteString("\nStderr:\n")
		result.WriteString(stderr.String())
	}
	if err != nil {
		result.WriteString(fmt.Sprintf("\nError: %v", err))
	}

	return result.String(), nil
}

// JSONValidator JSON 验证工具
type JSONValidator struct{}

func NewJSONValidator() *JSONValidator {
	return &JSONValidator{}
}

func (t *JSONValidator) Name() string {
	return "json_validator"
}

func (t *JSONValidator) Description() string {
	return "验证 JSON 格式是否正确，并尝试修复常见错误"
}

func (t *JSONValidator) InputSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"json_string": map[string]any{
				"type":        "string",
				"description": "要验证的 JSON 字符串",
			},
		},
		"required": []string{"json_string"},
	}
}

func (t *JSONValidator) Run(ctx context.Context, input string) (string, error) {
	var args struct {
		JSONString string `json:"json_string"`
	}

	if err := json.Unmarshal([]byte(input), &args); err != nil {
		return "", fmt.Errorf("parse input: %w", err)
	}

	// 尝试解析
	var data any
	if err := json.Unmarshal([]byte(args.JSONString), &data); err != nil {
		// 尝试修复常见错误
		fixed := t.tryFix(args.JSONString)
		if err2 := json.Unmarshal([]byte(fixed), &data); err2 != nil {
			return fmt.Sprintf(`{"valid": false, "error": "%s"}`, err.Error()), nil
		}
		return fmt.Sprintf(`{"valid": true, "fixed": true, "data": %s}`, fixed), nil
	}

	return `{"valid": true, "fixed": false}`, nil
}

func (t *JSONValidator) tryFix(s string) string {
	// 尝试提取 JSON 部分
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}") + 1
	if start != -1 && end > start {
		s = s[start:end]
	}

	// 替换单引号为双引号
	s = strings.ReplaceAll(s, "'", "\"")

	// 移除尾部逗号
	s = strings.ReplaceAll(s, ",}", "}")
	s = strings.ReplaceAll(s, ",]", "]")

	return s
}
