package config

import "time"

// Config 全局配置
type Config struct {
	Models  ModelConfig
	Extract ExtractConfig
	Output  OutputConfig
	GitHub  GitHubConfig
}

// ModelConfig 模型配置
type ModelConfig struct {
	Zhipu    ZhipuConfig
	Primary  string   // 主模型
	Fallback []string // 备用模型
}

type ZhipuConfig struct {
	APIKey  string
	BaseURL string
}

// ModelDef 模型定义
type ModelDef struct {
	Name        string
	Concurrency int
	Timeout     time.Duration
	UseCase     string // qa, code, reasoning, general
}

// ExtractConfig 抽取配置
type ExtractConfig struct {
	MaxSamplesPerTopic int
	MaxSubtopics       int
	MaxDepth           int
	MaxTokens          int
	ContinueMode       bool
	QualityThreshold   float64 // 质量阈值
}

// OutputConfig 输出配置
type OutputConfig struct {
	BaseDir      string
	Format       string // jsonl, markdown, both
	AutoCommit   bool
	CommitPrefix string
}

// GitHubConfig GitHub 配置
type GitHubConfig struct {
	Enabled    bool
	Repository string
	Branch     string
	Token      string
}

// DefaultConfig 默认配置
var DefaultConfig = &Config{
	Models: ModelConfig{
		Zhipu: ZhipuConfig{
			APIKey:  "",
			BaseURL: "",
		},
		Primary:  "",
		Fallback: []string{},
	},
	Extract: ExtractConfig{
		MaxSamplesPerTopic: 5,
		MaxSubtopics:       6,
		MaxDepth:           3,
		MaxTokens:          2048,
		ContinueMode:       true,
		QualityThreshold:   0.7,
	},
	Output: OutputConfig{
		BaseDir:      "./knowledge_base",
		Format:       "both",
		AutoCommit:   false,
		CommitPrefix: "knowledge:",
	},
	GitHub: GitHubConfig{
		Enabled: false,
	},
}

// AvailableModels 可用模型列表
var AvailableModels = []ModelDef{}

// KnowledgeDomains 知识领域定义
var KnowledgeDomains = []Domain{
	// ==================== 编程语言 ====================
	{
		ID:          "python",
		Name:        "Python",
		Category:    "编程语言",
		Description: "Python编程语言全面学习",
		Topics: []string{
			"基础语法", "数据类型", "函数与装饰器", "面向对象",
			"异常处理", "文件操作", "并发编程", "异步编程",
			"标准库", "第三方库", "性能优化", "调试技巧",
		},
	},
	{
		ID:          "go",
		Name:        "Go语言",
		Category:    "编程语言",
		Description: "Go语言系统学习",
		Topics: []string{
			"基础语法", "数据类型", "函数与方法", "接口设计",
			"goroutine并发", "Channel通信", "sync包", "context",
			"错误处理", "反射", "泛型", "性能调优",
		},
	},
	{
		ID:          "javascript",
		Name:        "JavaScript",
		Category:    "编程语言",
		Description: "JavaScript全栈开发",
		Topics: []string{
			"ES6+语法", "异步编程", "原型继承", "闭包作用域",
			"事件循环", "TypeScript", "Node.js", "前端框架",
		},
	},

	// ==================== 嵌入式开发 ====================
	{
		ID:          "stm32",
		Name:        "STM32",
		Category:    "嵌入式开发",
		Description: "STM32微控制器开发",
		Topics: []string{
			"架构原理", "GPIO编程", "中断系统", "定时器",
			"ADC/DAC", "USART", "SPI", "I2C",
			"DMA", "低功耗", "Bootloader", "调试技巧",
		},
	},
	{
		ID:          "hal",
		Name:        "HAL库",
		Category:    "嵌入式开发",
		Description: "STM32 HAL库开发",
		Topics: []string{
			"HAL架构", "HAL_GPIO", "HAL_TIM", "HAL_UART",
			"HAL_SPI", "HAL_I2C", "HAL_ADC", "HAL_DMA",
			"中断回调", "CubeMX", "HAL最佳实践",
		},
	},
	{
		ID:          "rtos",
		Name:        "RTOS",
		Category:    "嵌入式开发",
		Description: "实时操作系统",
		Topics: []string{
			"RTOS概念", "任务管理", "调度算法", "信号量",
			"互斥锁", "消息队列", "FreeRTOS", "RT-Thread",
		},
	},

	// ==================== 编程思想 ====================
	{
		ID:          "design-patterns",
		Name:        "设计模式",
		Category:    "编程思想",
		Description: "软件设计模式",
		Topics: []string{
			"创建型模式", "结构型模式", "行为型模式",
			"单例模式", "工厂模式", "观察者模式", "策略模式",
			"装饰器模式", "代理模式", "模板方法",
		},
	},
	{
		ID:          "solid",
		Name:        "SOLID原则",
		Category:    "编程思想",
		Description: "面向对象设计原则",
		Topics: []string{
			"单一职责", "开闭原则", "里氏替换",
			"接口隔离", "依赖倒置", "组合优于继承",
		},
	},
	{
		ID:          "clean-code",
		Name:        "代码质量",
		Category:    "编程思想",
		Description: "代码质量与最佳实践",
		Topics: []string{
			"命名规范", "代码可读性", "重构技巧",
			"单元测试", "代码审查", "技术债务",
		},
	},

	// ==================== 提示词工程 ====================
	{
		ID:          "prompt-engineering",
		Name:        "提示词工程",
		Category:    "AI应用",
		Description: "LLM提示词设计与优化",
		Topics: []string{
			"提示词基础", "Few-shot学习", "Chain-of-Thought",
			"角色设定", "输出格式控制", "提示词模板",
			"提示词优化", "提示词安全", "多轮对话设计",
		},
	},

	// ==================== DevOps ====================
	{
		ID:          "github-actions",
		Name:        "GitHub Actions",
		Category:    "DevOps",
		Description: "GitHub Actions CI/CD",
		Topics: []string{
			"工作流语法", "触发器", "作业与步骤",
			"环境变量", "密钥管理", "矩阵构建",
			"自定义Action", "缓存优化", "最佳实践",
		},
	},

	// ==================== 算法 ====================
	{
		ID:          "algorithms",
		Name:        "算法",
		Category:    "算法与数据结构",
		Description: "经典算法",
		Topics: []string{
			"排序算法", "搜索算法", "动态规划", "贪心算法",
			"回溯算法", "图算法", "字符串算法", "数学算法",
		},
	},
	{
		ID:          "data-structures",
		Name:        "数据结构",
		Category:    "算法与数据结构",
		Description: "常用数据结构",
		Topics: []string{
			"数组链表", "栈队列", "哈希表", "二叉树",
			"堆", "图", "字典树", "并查集",
		},
	},
}

// Domain 知识领域
type Domain struct {
	ID          string
	Name        string
	Category    string
	Description string
	Topics      []string
}
