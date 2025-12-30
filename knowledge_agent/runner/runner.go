package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"knowledge-agent/agent/llmagent"
	"knowledge-agent/agent/specialized"
	"knowledge-agent/config"
	"knowledge-agent/event"
	"knowledge-agent/graph"
	"knowledge-agent/model"
	"knowledge-agent/model/zhipu"
)

// Runner 知识抽取运行器
type Runner struct {
	cfg    *config.Config
	models map[string]model.Model

	// 统计
	stats   *Stats
	statsMu sync.RWMutex

	// 输出
	outputDir string
}

// Stats 统计信息
type Stats struct {
	StartTime      time.Time
	TotalTasks     int32
	CompletedTasks int32
	FailedTasks    int32
	TotalSamples   int32
	DomainStats    map[string]*DomainStats
}

// DomainStats 领域统计
type DomainStats struct {
	Samples int32
	Topics  int32
}

// NewRunner 创建运行器
func NewRunner(cfg *config.Config) *Runner {
	r := &Runner{
		cfg:       cfg,
		models:    make(map[string]model.Model),
		outputDir: cfg.Output.BaseDir,
		stats: &Stats{
			StartTime:   time.Now(),
			DomainStats: make(map[string]*DomainStats),
		},
	}

	// 初始化模型
	r.initModels()

	return r
}

// initModels 初始化模型
func (r *Runner) initModels() {
	for _, modelDef := range config.AvailableModels {
		r.models[modelDef.Name] = zhipu.New(
			modelDef.Name,
			zhipu.WithAPIKey(r.cfg.Models.Zhipu.APIKey),
			zhipu.WithBaseURL(r.cfg.Models.Zhipu.BaseURL),
			zhipu.WithConcurrency(modelDef.Concurrency),
		)
	}
}

// GetModel 获取模型
func (r *Runner) GetModel(name string) model.Model {
	if m, ok := r.models[name]; ok {
		return m
	}
	// 返回主模型
	return r.models[r.cfg.Models.Primary]
}

// Run 运行知识抽取
func (r *Runner) Run(ctx context.Context, domains []config.Domain) error {
	r.printHeader()

	// 确保输出目录存在
	if err := os.MkdirAll(r.outputDir, 0755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	// 创建工作流图
	workflow := r.buildWorkflow()
	executor := graph.NewExecutor(workflow)

	// 处理每个领域
	for _, domain := range domains {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		fmt.Printf("\n📚 处理领域: %s (%s)\n", domain.Name, domain.Category)

		for _, topic := range domain.Topics {
			// 构建初始状态
			state := graph.State{
				"domain":            domain.Name,
				"category":          domain.Category,
				"topic":             topic,
				"description":       domain.Description,
				graph.StateKeyInput: fmt.Sprintf("领域: %s, 主题: %s", domain.Name, topic),
			}

			// 执行工作流
			eventChan, err := executor.Execute(ctx, state)
			if err != nil {
				fmt.Printf("  ❌ 执行失败: %v\n", err)
				continue
			}

			// 处理事件
			for ev := range eventChan {
				r.handleEvent(ev, domain.Name, topic)
			}
		}
	}

	r.printStats()
	return nil
}

// buildWorkflow 构建工作流图
func (r *Runner) buildWorkflow() *graph.Graph {
	primaryModel := r.GetModel(r.cfg.Models.Primary)

	// 创建专业 Agent
	qaAgent := specialized.NewQAAgent(primaryModel)
	codeAgent := specialized.NewCodeAgent(primaryModel)

	return graph.NewBuilder("knowledge-extraction").
		// 1. 规划节点 - 分析主题，决定生成什么类型的内容
		AddNode("plan", func(ctx context.Context, state graph.State) (graph.State, error) {
			domain := state.GetString("domain")
			topic := state.GetString("topic")

			// 决定生成的内容类型
			state.Set("task_types", []string{"qa", "code", "summary"})
			state.Set("samples_per_type", r.cfg.Extract.MaxSamplesPerTopic)

			fmt.Printf("  📋 规划: %s - %s\n", domain, topic)
			return state, nil
		}).
		// 2. QA 生成节点
		AddAgentNode("generate_qa", qaAgent).
		// 3. 代码生成节点
		AddAgentNode("generate_code", codeAgent).
		// 4. 验证节点
		AddNode("validate", func(ctx context.Context, state graph.State) (graph.State, error) {
			// 简单验证：检查输出是否为空
			output := state.GetString(graph.StateKeyOutput)
			if output == "" {
				state.Set("valid", false)
			} else {
				state.Set("valid", true)
			}
			return state, nil
		}).
		// 5. 保存节点
		AddNode("save", func(ctx context.Context, state graph.State) (graph.State, error) {
			return r.saveOutput(state)
		}).
		// 6. 结束节点
		AddNode("end", func(ctx context.Context, state graph.State) (graph.State, error) {
			return state, nil
		}).
		// 定义边
		AddEdge("plan", "generate_qa").
		AddEdge("generate_qa", "validate").
		AddConditionalEdge("validate", "save", func(ctx context.Context, state graph.State) bool {
			valid, _ := state.Get("valid")
			return valid == true
		}).
		AddConditionalEdge("validate", "end", func(ctx context.Context, state graph.State) bool {
			valid, _ := state.Get("valid")
			return valid != true
		}).
		AddEdge("save", "end").
		SetEntryPoint("plan").
		SetEndNode("end").
		Build()
}

// saveOutput 保存输出
func (r *Runner) saveOutput(state graph.State) (graph.State, error) {
	domain := state.GetString("domain")
	category := state.GetString("category")
	topic := state.GetString("topic")
	output := state.GetString(graph.StateKeyOutput)

	if output == "" {
		return state, nil
	}

	// 构建文件路径
	dirPath := filepath.Join(r.outputDir, category, domain)
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return state, err
	}

	fileName := sanitizeFileName(topic) + ".jsonl"
	filePath := filepath.Join(dirPath, fileName)

	// 追加写入
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return state, err
	}
	defer file.Close()

	// 构建样本
	sample := map[string]any{
		"domain":       domain,
		"category":     category,
		"topic":        topic,
		"content":      output,
		"extracted_at": time.Now().Format(time.RFC3339),
	}

	data, _ := json.Marshal(sample)
	file.Write(data)
	file.WriteString("\n")

	atomic.AddInt32(&r.stats.TotalSamples, 1)
	atomic.AddInt32(&r.stats.CompletedTasks, 1)

	fmt.Printf("  ✅ 保存: %s\n", filePath)

	return state, nil
}

// handleEvent 处理事件
func (r *Runner) handleEvent(ev *event.Event, domain, topic string) {
	switch ev.Type {
	case event.TypeProgress:
		if ev.Progress != nil {
			fmt.Printf("  📊 进度: %d/%d - %s\n", ev.Progress.Current, ev.Progress.Total, ev.Progress.Message)
		}
	case event.TypeError:
		if ev.Error != nil {
			fmt.Printf("  ❌ 错误: %s - %s\n", ev.Error.Code, ev.Error.Message)
			atomic.AddInt32(&r.stats.FailedTasks, 1)
		}
	case event.TypeCompletion:
		// 完成
	}
}

// printHeader 打印头部
func (r *Runner) printHeader() {
	fmt.Println("============================================================")
	fmt.Println("🚀 Knowledge Agent - 基于 trpc-agent-go 架构")
	fmt.Println("   知识抽取 · 函数调用 · 代码生成 · 结构化存储")
	fmt.Println("============================================================")
	fmt.Printf("📦 主模型: %s\n", r.cfg.Models.Primary)
	fmt.Printf("📁 输出目录: %s\n", r.outputDir)
	fmt.Println("============================================================")
}

// printStats 打印统计
func (r *Runner) printStats() {
	duration := time.Since(r.stats.StartTime)

	fmt.Println("\n============================================================")
	fmt.Println("✨ 抽取完成!")
	fmt.Println("============================================================")
	fmt.Printf("⏱️  耗时: %v\n", duration.Round(time.Second))
	fmt.Printf("📊 任务: 成功 %d, 失败 %d\n", r.stats.CompletedTasks, r.stats.FailedTasks)
	fmt.Printf("📝 样本: %d\n", r.stats.TotalSamples)
	fmt.Printf("📁 输出: %s\n", r.outputDir)
	fmt.Println("============================================================")
}

func sanitizeFileName(name string) string {
	replacer := map[rune]rune{
		'/': '_', '\\': '_', ':': '_', '*': '_',
		'?': '_', '"': '_', '<': '_', '>': '_', '|': '_',
	}
	result := make([]rune, 0, len(name))
	for _, r := range name {
		if rep, ok := replacer[r]; ok {
			result = append(result, rep)
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}

// SimpleExtract 简单抽取（不使用图）
func (r *Runner) SimpleExtract(ctx context.Context, domains []config.Domain) error {
	r.printHeader()

	primaryModel := r.GetModel(r.cfg.Models.Primary)
	qaAgent := specialized.NewQAAgent(primaryModel)

	for _, domain := range domains {
		fmt.Printf("\n📚 处理领域: %s\n", domain.Name)

		for _, topic := range domain.Topics {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			fmt.Printf("  📝 主题: %s\n", topic)

			// 生成多个样本
			for i := 0; i < r.cfg.Extract.MaxSamplesPerTopic; i++ {
				sample, err := qaAgent.GenerateQA(ctx, domain.Name, topic, topic)
				if err != nil {
					fmt.Printf("    ❌ 生成失败: %v\n", err)
					atomic.AddInt32(&r.stats.FailedTasks, 1)
					continue
				}

				// 保存
				if err := r.saveSample(domain, topic, sample); err != nil {
					fmt.Printf("    ❌ 保存失败: %v\n", err)
					continue
				}

				atomic.AddInt32(&r.stats.CompletedTasks, 1)
				atomic.AddInt32(&r.stats.TotalSamples, 1)
				fmt.Printf("    ✅ 样本 %d/%d\n", i+1, r.cfg.Extract.MaxSamplesPerTopic)
			}
		}
	}

	r.printStats()
	return nil
}

// saveSample 保存样本
func (r *Runner) saveSample(domain config.Domain, topic string, sample *specialized.QASample) error {
	dirPath := filepath.Join(r.outputDir, domain.Category, domain.Name)
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return err
	}

	fileName := sanitizeFileName(topic) + ".jsonl"
	filePath := filepath.Join(dirPath, fileName)

	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	data, _ := json.Marshal(sample)
	file.Write(data)
	file.WriteString("\n")

	return nil
}

// 确保 llmagent 被导入
var _ = llmagent.New
