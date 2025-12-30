package extractor

import "time"

// Task 抽取任务
type Task struct {
	ID          string
	Domain      string // 领域
	Category    string // 分类
	Topic       string // 主题
	Subtopic    string // 子主题
	Description string
	Depth       int
	TaskType    TaskType // 任务类型
}

type TaskType int

const (
	TaskTypeQA       TaskType = iota // 问答生成
	TaskTypeExpand                   // 子主题扩展
	TaskTypeSummary                  // 知识总结
	TaskTypeExample                  // 代码示例
	TaskTypePractice                 // 实践练习
)

// Sample 抽取的样本
type Sample struct {
	ID          string    `json:"id"`
	Domain      string    `json:"domain"`
	Category    string    `json:"category"`
	Topic       string    `json:"topic"`
	Subtopic    string    `json:"subtopic"`
	Type        string    `json:"type"` // qa, summary, example, practice
	Question    string    `json:"question"`
	Answer      string    `json:"answer"`
	Reasoning   string    `json:"reasoning,omitempty"`
	CodeExample string    `json:"code_example,omitempty"`
	Difficulty  string    `json:"difficulty,omitempty"`
	Tags        []string  `json:"tags,omitempty"`
	Model       string    `json:"model"`
	ExtractedAt time.Time `json:"extracted_at"`
	ParseFailed bool      `json:"parse_failed,omitempty"`
}

// SubtopicResult 子主题扩展结果
type SubtopicResult struct {
	ParentTopic string
	Subtopics   []Subtopic
}

type Subtopic struct {
	Name        string
	Description string
}

// Stats 统计信息
type Stats struct {
	TotalTasks     int32
	CompletedTasks int32
	FailedTasks    int32
	TotalSamples   int
	StartTime      time.Time
	ModelStats     map[string]*ModelStats
	DomainStats    map[string]*DomainStats
}

type ModelStats struct {
	Requests  int
	Successes int
	Failures  int
	Tokens    int
}

type DomainStats struct {
	Samples int
	Topics  int
}

// Progress 进度信息（用于断点续传）
type Progress struct {
	LastDomain   string    `json:"last_domain"`
	LastTopic    string    `json:"last_topic"`
	TotalSamples int       `json:"total_samples"`
	UpdatedAt    time.Time `json:"updated_at"`
}
