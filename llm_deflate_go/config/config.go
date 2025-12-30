package config

import "time"

// 智谱 API 配置
type ZhipuConfig struct {
	APIKey  string
	BaseURL string
}

// 模型配置
type ModelConfig struct {
	Name        string
	Concurrency int           // 并发数
	Timeout     time.Duration // 超时时间
	Priority    int           // 优先级，数字越小越优先
}

// 抽取配置
type ExtractConfig struct {
	MaxSamplesPerTopic int    // 每个主题样本数
	MaxSubtopics       int    // 子主题数
	MaxDepth           int    // 递归深度
	MaxTokens          int    // 最大生成 token
	OutputDir          string // 输出目录
	ContinueMode       bool   // 持续抽取模式
	SaveInterval       int    // 保存间隔（秒）
}

// 默认配置
var DefaultConfig = &Config{
	Zhipu: ZhipuConfig{
		APIKey:  "",
		BaseURL: "",
	},
	// 使用更稳定的模型配置
	Models: []ModelConfig{
		{Name: "glm-4-flash", Concurrency: 500, Timeout: 60 * time.Second, Priority: 1},
		{Name: "glm-z1-flash", Concurrency: 35, Timeout: 90 * time.Second, Priority: 2},
	},
	Extract: ExtractConfig{
		MaxSamplesPerTopic: 5, // 每个主题5个样本
		MaxSubtopics:       6, // 每个主题6个子主题
		MaxDepth:           4, // 递归4层深度
		MaxTokens:          2048,
		OutputDir:          "./knowledge_base",
		ContinueMode:       true, // 持续抽取
		SaveInterval:       30,
	},
}

type Config struct {
	Zhipu   ZhipuConfig
	Models  []ModelConfig
	Extract ExtractConfig
}

// 知识领域定义 - 大幅扩展
var KnowledgeDomains = []Domain{
	// // ==================== 编程语言 ====================
	// {
	// 	Name:        "Python",
	// 	Category:    "编程语言",
	// 	Description: "Python编程语言全面学习",
	// 	Subtopics: []string{
	// 		"Python基础语法", "数据类型与结构", "函数与装饰器", "面向对象编程",
	// 		"异常处理", "文件操作", "模块与包", "迭代器与生成器",
	// 		"并发编程", "异步编程asyncio", "元编程", "类型注解",
	// 		"标准库精讲", "第三方库生态", "性能优化", "调试技巧",
	// 	},
	// },
	// {
	// 	Name:        "Go语言",
	// 	Category:    "编程语言",
	// 	Description: "Go语言系统学习",
	// 	Subtopics: []string{
	// 		"Go基础语法", "数据类型", "函数与方法", "接口设计",
	// 		"并发编程goroutine", "Channel通信", "sync包", "context包",
	// 		"错误处理", "反射机制", "泛型编程", "内存管理",
	// 		"标准库", "测试与基准", "性能调优", "工程实践",
	// 	},
	// },
	// {
	// 	Name:        "JavaScript",
	// 	Category:    "编程语言",
	// 	Description: "JavaScript全栈开发",
	// 	Subtopics: []string{
	// 		"ES6+语法", "异步编程Promise", "原型与继承", "闭包与作用域",
	// 		"事件循环", "模块化", "TypeScript", "Node.js",
	// 		"前端框架React", "前端框架Vue", "构建工具", "测试",
	// 	},
	// },
	// {
	// 	Name:        "Rust",
	// 	Category:    "编程语言",
	// 	Description: "Rust系统编程",
	// 	Subtopics: []string{
	// 		"所有权系统", "借用与生命周期", "模式匹配", "错误处理",
	// 		"泛型与trait", "并发安全", "智能指针", "宏编程",
	// 	},
	// },
	// {
	// 	Name:        "C语言",
	// 	Category:    "编程语言",
	// 	Description: "C语言底层编程",
	// 	Subtopics: []string{
	// 		"指针与内存", "数据结构实现", "文件IO", "预处理器",
	// 		"内存管理", "位操作", "系统调用", "嵌入式C",
	// 	},
	// },

	// // ==================== 嵌入式开发 ====================
	// {
	// 	Name:        "STM32",
	// 	Category:    "嵌入式开发",
	// 	Description: "STM32微控制器开发",
	// 	Subtopics: []string{
	// 		"STM32架构", "GPIO编程", "中断系统NVIC", "定时器TIM",
	// 		"ADC模数转换", "DAC数模转换", "USART串口", "SPI通信",
	// 		"I2C通信", "DMA传输", "RTC实时时钟", "看门狗",
	// 		"低功耗模式", "Flash编程", "Bootloader", "RTOS移植",
	// 	},
	// },
	// {
	// 	Name:        "HAL库",
	// 	Category:    "嵌入式开发",
	// 	Description: "STM32 HAL库开发",
	// 	Subtopics: []string{
	// 		"HAL库架构", "HAL_GPIO", "HAL_TIM", "HAL_UART",
	// 		"HAL_SPI", "HAL_I2C", "HAL_ADC", "HAL_DMA",
	// 		"HAL中断回调", "HAL低功耗", "CubeMX配置", "HAL调试技巧",
	// 	},
	// },
	// {
	// 	Name:        "RTOS",
	// 	Category:    "嵌入式开发",
	// 	Description: "实时操作系统",
	// 	Subtopics: []string{
	// 		"RTOS基础概念", "任务管理", "任务调度", "信号量",
	// 		"互斥锁", "消息队列", "事件标志", "软件定时器",
	// 		"内存管理", "FreeRTOS", "RT-Thread", "任务间通信",
	// 	},
	// },
	// {
	// 	Name:        "嵌入式通信协议",
	// 	Category:    "嵌入式开发",
	// 	Description: "嵌入式常用通信协议",
	// 	Subtopics: []string{
	// 		"UART协议", "SPI协议", "I2C协议", "CAN总线",
	// 		"Modbus协议", "MQTT协议", "TCP/IP协议栈", "蓝牙BLE",
	// 		"WiFi开发", "LoRa通信", "Zigbee", "USB协议",
	// 	},
	// },

	// // ==================== 数据结构与算法 ====================
	// {
	// 	Name:        "数据结构",
	// 	Category:    "算法与数据结构",
	// 	Description: "常用数据结构",
	// 	Subtopics: []string{
	// 		"数组与链表", "栈与队列", "哈希表", "二叉树",
	// 		"平衡树AVL/红黑树", "堆", "图", "字典树Trie",
	// 		"并查集", "线段树", "跳表", "布隆过滤器",
	// 	},
	// },
	// {
	// 	Name:        "算法",
	// 	Category:    "算法与数据结构",
	// 	Description: "经典算法",
	// 	Subtopics: []string{
	// 		"排序算法", "搜索算法", "动态规划", "贪心算法",
	// 		"回溯算法", "分治算法", "图算法", "字符串算法",
	// 		"数学算法", "位运算技巧", "双指针", "滑动窗口",
	// 	},
	// },
	// {
	// 	Name:        "LeetCode题型",
	// 	Category:    "算法与数据结构",
	// 	Description: "LeetCode刷题技巧",
	// 	Subtopics: []string{
	// 		"数组题型", "链表题型", "树题型", "图题型",
	// 		"动态规划题型", "回溯题型", "贪心题型", "设计题型",
	// 	},
	// },

	// // ==================== 编程思想与设计 ====================
	// {
	// 	Name:        "设计模式",
	// 	Category:    "编程思想",
	// 	Description: "软件设计模式",
	// 	Subtopics: []string{
	// 		"单例模式", "工厂模式", "抽象工厂", "建造者模式",
	// 		"原型模式", "适配器模式", "装饰器模式", "代理模式",
	// 		"外观模式", "桥接模式", "组合模式", "享元模式",
	// 		"策略模式", "模板方法", "观察者模式", "迭代器模式",
	// 		"责任链模式", "命令模式", "备忘录模式", "状态模式",
	// 		"访问者模式", "中介者模式", "解释器模式",
	// 	},
	// },
	{
		Name:        "SOLID原则",
		Category:    "编程思想",
		Description: "面向对象设计原则",
		Subtopics: []string{
			"单一职责原则", "开闭原则", "里氏替换原则",
			"接口隔离原则", "依赖倒置原则", "迪米特法则",
			"组合优于继承", "面向接口编程",
		},
	},
	{
		Name:        "编程范式",
		Category:    "编程思想",
		Description: "编程范式与思想",
		Subtopics: []string{
			"面向对象编程OOP", "函数式编程FP", "响应式编程",
			"面向切面编程AOP", "声明式编程", "事件驱动编程",
			"并发编程模型", "Actor模型",
		},
	},
	{
		Name:        "代码质量",
		Category:    "编程思想",
		Description: "代码质量与最佳实践",
		Subtopics: []string{
			"代码可读性", "命名规范", "注释规范", "代码重构",
			"代码复用", "错误处理最佳实践", "日志规范", "单元测试",
			"代码审查", "技术债务", "防御性编程",
		},
	},
	{
		Name:        "架构设计",
		Category:    "编程思想",
		Description: "软件架构设计",
		Subtopics: []string{
			"分层架构", "微服务架构", "事件驱动架构", "领域驱动设计DDD",
			"CQRS模式", "六边形架构", "整洁架构", "服务网格",
		},
	},

	// ==================== 系统设计 ====================
	{
		Name:        "分布式系统",
		Category:    "系统设计",
		Description: "分布式系统设计",
		Subtopics: []string{
			"CAP理论", "一致性协议", "分布式事务", "分布式锁",
			"分布式ID", "负载均衡", "服务发现", "熔断降级",
			"限流算法", "分布式缓存", "消息队列", "分布式存储",
		},
	},
	{
		Name:        "数据库",
		Category:    "系统设计",
		Description: "数据库设计与优化",
		Subtopics: []string{
			"SQL基础", "索引优化", "查询优化", "事务隔离级别",
			"锁机制", "分库分表", "读写分离", "MySQL调优",
			"PostgreSQL", "Redis", "MongoDB", "Elasticsearch",
		},
	},
	{
		Name:        "DevOps",
		Category:    "系统设计",
		Description: "DevOps实践",
		Subtopics: []string{
			"Docker容器", "Kubernetes", "CI/CD", "GitOps",
			"监控告警", "日志系统", "链路追踪", "混沌工程",
		},
	},

	// ==================== 网络编程 ====================
	{
		Name:        "网络协议",
		Category:    "网络编程",
		Description: "网络协议与编程",
		Subtopics: []string{
			"TCP/IP协议", "HTTP协议", "HTTPS/TLS", "WebSocket",
			"gRPC", "RESTful API设计", "GraphQL", "网络安全",
		},
	},
}

// Domain 知识领域
type Domain struct {
	Name        string
	Category    string
	Description string
	Subtopics   []string
}

// Topic 主题（兼容旧代码）
type Topic struct {
	Name        string
	Description string
}
