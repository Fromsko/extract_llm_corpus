package extractor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"llm-deflate-go/config"
	"llm-deflate-go/model"

	"github.com/google/uuid"
	"github.com/schollz/progressbar/v3"
)

// Engine 抽取引擎
type Engine struct {
	client *model.ZhipuClient
	cfg    *config.Config

	// 任务队列
	taskQueue   chan Task
	resultQueue chan *Sample

	// 统计
	stats   *Stats
	statsMu sync.RWMutex

	// 输出
	outputDir string
	outputMu  sync.Mutex

	// 进度条
	bar *progressbar.ProgressBar

	// 持续运行控制
	running bool
}

// NewEngine 创建引擎
func NewEngine(cfg *config.Config) (*Engine, error) {
	client := model.NewZhipuClient(cfg.Zhipu, cfg.Models)

	// 创建输出目录
	if err := os.MkdirAll(cfg.Extract.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}

	return &Engine{
		client:      client,
		cfg:         cfg,
		taskQueue:   make(chan Task, 5000),
		resultQueue: make(chan *Sample, 1000),
		stats: &Stats{
			StartTime:   time.Now(),
			ModelStats:  make(map[string]*ModelStats),
			DomainStats: make(map[string]*DomainStats),
		},
		outputDir: cfg.Extract.OutputDir,
		running:   true,
	}, nil
}

// Run 运行抽取
func (e *Engine) Run(ctx context.Context, domains []config.Domain) error {
	e.printHeader()

	// 启动结果写入协程
	var writerWg sync.WaitGroup
	writerWg.Add(1)
	go func() {
		defer writerWg.Done()
		e.resultWriter(ctx)
	}()

	// 启动工作协程池
	var workerWg sync.WaitGroup
	totalWorkers := 0
	for _, modelCfg := range e.cfg.Models {
		totalWorkers += modelCfg.Concurrency
	}

	for _, modelCfg := range e.cfg.Models {
		for i := 0; i < modelCfg.Concurrency; i++ {
			workerWg.Add(1)
			go func(id int, mcfg config.ModelConfig) {
				defer workerWg.Done()
				worker := NewWorker(id, e.client, &e.cfg.Extract, mcfg)
				e.runWorker(ctx, worker)
			}(i, modelCfg)
		}
	}

	// 持续抽取模式
	if e.cfg.Extract.ContinueMode {
		go e.continuousTaskGenerator(ctx, domains)
	} else {
		// 一次性生成所有任务
		allTasks := e.generateAllTasks(ctx, domains)
		e.stats.TotalTasks = int32(len(allTasks))

		// 创建进度条
		e.bar = progressbar.NewOptions(len(allTasks),
			progressbar.OptionSetDescription("抽取进度"),
			progressbar.OptionShowCount(),
			progressbar.OptionSetWidth(50),
		)

		// 分发任务
		go func() {
			for _, task := range allTasks {
				select {
				case e.taskQueue <- task:
				case <-ctx.Done():
					return
				}
			}
			close(e.taskQueue)
		}()
	}

	// 等待所有 worker 完成
	workerWg.Wait()
	close(e.resultQueue)

	// 等待写入完成
	writerWg.Wait()

	// 打印统计
	e.printStats()

	return nil
}

// continuousTaskGenerator 持续生成任务
func (e *Engine) continuousTaskGenerator(ctx context.Context, domains []config.Domain) {
	round := 0
	for e.running {
		round++
		fmt.Printf("\n🔄 第 %d 轮抽取开始...\n", round)

		for _, domain := range domains {
			select {
			case <-ctx.Done():
				close(e.taskQueue)
				return
			default:
			}

			e.generateDomainTasks(ctx, domain, 0)
		}

		// 每轮之间休息一下
		fmt.Printf("✅ 第 %d 轮完成，已生成 %d 个样本\n", round, e.stats.TotalSamples)
		time.Sleep(5 * time.Second)
	}
	close(e.taskQueue)
}

// generateDomainTasks 为单个领域生成任务
func (e *Engine) generateDomainTasks(ctx context.Context, domain config.Domain, depth int) {
	// 为每个预定义的子主题生成任务
	for _, subtopic := range domain.Subtopics {
		e.generateTopicTasks(ctx, domain.Name, domain.Category, subtopic, subtopic, depth)
	}

	// 如果深度允许，继续扩展
	if depth < e.cfg.Extract.MaxDepth {
		worker := NewWorker(0, e.client, &e.cfg.Extract, e.cfg.Models[0])

		for _, subtopic := range domain.Subtopics {
			expanded, err := worker.ExpandSubtopics(ctx, domain.Name, subtopic, subtopic)
			if err != nil {
				continue
			}

			for _, sub := range expanded {
				e.generateTopicTasks(ctx, domain.Name, domain.Category, subtopic, sub.Name, depth+1)
			}
		}
	}
}

// generateTopicTasks 为单个主题生成多种类型的任务
func (e *Engine) generateTopicTasks(ctx context.Context, domain, category, topic, subtopic string, depth int) {
	taskTypes := []TaskType{TaskTypeQA, TaskTypeSummary, TaskTypeExample, TaskTypePractice}

	for _, taskType := range taskTypes {
		for i := 0; i < e.cfg.Extract.MaxSamplesPerTopic; i++ {
			task := Task{
				ID:          uuid.New().String(),
				Domain:      domain,
				Category:    category,
				Topic:       topic,
				Subtopic:    subtopic,
				Description: subtopic,
				Depth:       depth,
				TaskType:    taskType,
			}

			select {
			case e.taskQueue <- task:
				atomic.AddInt32((*int32)(&e.stats.TotalTasks), 1)
			case <-ctx.Done():
				return
			}
		}
	}
}

// generateAllTasks 一次性生成所有任务
func (e *Engine) generateAllTasks(ctx context.Context, domains []config.Domain) []Task {
	var tasks []Task
	var tasksMu sync.Mutex

	fmt.Println("\n📋 正在生成任务列表...")

	for _, domain := range domains {
		for _, subtopic := range domain.Subtopics {
			taskTypes := []TaskType{TaskTypeQA, TaskTypeSummary, TaskTypeExample}

			for _, taskType := range taskTypes {
				for i := 0; i < e.cfg.Extract.MaxSamplesPerTopic; i++ {
					task := Task{
						ID:          uuid.New().String(),
						Domain:      domain.Name,
						Category:    domain.Category,
						Topic:       subtopic,
						Subtopic:    subtopic,
						Description: subtopic,
						Depth:       0,
						TaskType:    taskType,
					}

					tasksMu.Lock()
					tasks = append(tasks, task)
					tasksMu.Unlock()
				}
			}
		}
	}

	fmt.Printf("✅ 共生成 %d 个任务\n\n", len(tasks))
	return tasks
}

// runWorker 运行单个 worker
func (e *Engine) runWorker(ctx context.Context, worker *Worker) {
	for task := range e.taskQueue {
		select {
		case <-ctx.Done():
			return
		default:
		}

		sample, err := worker.ProcessTask(ctx, task)

		e.statsMu.Lock()
		if e.stats.ModelStats[worker.modelCfg.Name] == nil {
			e.stats.ModelStats[worker.modelCfg.Name] = &ModelStats{}
		}
		ms := e.stats.ModelStats[worker.modelCfg.Name]
		ms.Requests++

		if err != nil {
			ms.Failures++
			atomic.AddInt32(&e.stats.FailedTasks, 1)
		} else {
			ms.Successes++
			atomic.AddInt32(&e.stats.CompletedTasks, 1)
			e.resultQueue <- sample
		}
		e.statsMu.Unlock()

		if e.bar != nil {
			e.bar.Add(1)
		}
	}
}

// resultWriter 结果写入协程 - 按领域/分类组织文件
func (e *Engine) resultWriter(ctx context.Context) {
	fileHandles := make(map[string]*os.File)
	defer func() {
		for _, f := range fileHandles {
			f.Close()
		}
	}()

	for sample := range e.resultQueue {
		// 构建文件路径: knowledge_base/分类/领域/主题.jsonl
		dirPath := filepath.Join(e.outputDir, sample.Category, sample.Domain)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			continue
		}

		// 清理文件名
		fileName := sanitizeFileName(sample.Topic) + ".jsonl"
		filePath := filepath.Join(dirPath, fileName)

		// 获取或创建文件句柄
		e.outputMu.Lock()
		file, ok := fileHandles[filePath]
		if !ok {
			var err error
			file, err = os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				e.outputMu.Unlock()
				continue
			}
			fileHandles[filePath] = file
		}

		// 写入数据
		data, _ := json.Marshal(sample)
		file.Write(data)
		file.WriteString("\n")

		e.stats.TotalSamples++

		// 更新领域统计
		if e.stats.DomainStats[sample.Domain] == nil {
			e.stats.DomainStats[sample.Domain] = &DomainStats{}
		}
		e.stats.DomainStats[sample.Domain].Samples++

		e.outputMu.Unlock()

		// 定期打印进度
		if e.stats.TotalSamples%100 == 0 {
			fmt.Printf("📝 已生成 %d 个样本...\n", e.stats.TotalSamples)
		}
	}
}

func sanitizeFileName(name string) string {
	// 替换不合法的文件名字符
	replacer := strings.NewReplacer(
		"/", "_", "\\", "_", ":", "_", "*", "_",
		"?", "_", "\"", "_", "<", "_", ">", "_", "|", "_",
	)
	return replacer.Replace(name)
}

func (e *Engine) printHeader() {
	fmt.Println("============================================================")
	fmt.Println("🚀 LLM-Deflate Go 知识抽取器 v2.0")
	fmt.Println("   持续抽取 · 多模型并发 · 结构化存储")
	fmt.Println("============================================================")
	fmt.Printf("📦 模型配置:\n")
	for _, m := range e.cfg.Models {
		fmt.Printf("   - %s (并发: %d)\n", m.Name, m.Concurrency)
	}
	fmt.Printf("📁 输出目录: %s\n", e.outputDir)
	fmt.Printf("🔄 持续模式: %v\n", e.cfg.Extract.ContinueMode)
	fmt.Println("============================================================")
}

func (e *Engine) printStats() {
	duration := time.Since(e.stats.StartTime)

	fmt.Println("\n============================================================")
	fmt.Println("✨ 抽取完成!")
	fmt.Println("============================================================")
	fmt.Printf("⏱️  耗时: %v\n", duration.Round(time.Second))
	fmt.Printf("📊 总任务: %d, 成功: %d, 失败: %d\n",
		e.stats.TotalTasks, e.stats.CompletedTasks, e.stats.FailedTasks)
	fmt.Printf("📝 生成样本: %d\n", e.stats.TotalSamples)

	fmt.Println("\n📈 模型统计:")
	for name, ms := range e.stats.ModelStats {
		if ms.Requests > 0 {
			successRate := float64(ms.Successes) / float64(ms.Requests) * 100
			fmt.Printf("   %s: 请求 %d, 成功 %d (%.1f%%)\n",
				name, ms.Requests, ms.Successes, successRate)
		}
	}

	fmt.Println("\n📚 领域统计:")
	for name, ds := range e.stats.DomainStats {
		fmt.Printf("   %s: %d 个样本\n", name, ds.Samples)
	}

	fmt.Printf("\n📁 输出目录: %s\n", e.outputDir)
	fmt.Println("============================================================")
}
