# 📚 Knowledge Agent - 知识抽取系统

基于 trpc-agent-go 架构的 LLM 知识抽取系统，支持多 Agent 协作、并发抽取、结构化输出。

## 核心特性

- **多 Agent 协作**: Planner → Extractor → Validator → Writer 流水线
- **并发抽取**: ParallelAgent 同时运行多个 Extractor
- **多模型支持**: GLM-4-Flash、GLM-Z1-Flash、DeepSeek、Qwen
- **结构化输出**: 按领域/主题组织 Markdown 知识库
- **GitHub Action**: 支持定时自动抽取

## 架构设计

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Runner Layer                                    │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Knowledge Runner                                 │   │
│  │  (Session管理, 进度追踪, 断点续传, 自动保存)                          │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Agent Layer                                     │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    GraphAgent (主编排)                               │   │
│  │  ┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐          │   │
│  │  │ Planner │───▶│Extractor│───▶│Validator│───▶│ Writer  │          │   │
│  │  │  Agent  │    │  Agent  │    │  Agent  │    │  Agent  │          │   │
│  │  └─────────┘    └─────────┘    └─────────┘    └─────────┘          │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                              │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │  QA Agent   │  │ Code Agent  │  │ HAL Agent   │  │Prompt Agent │        │
│  │  (问答生成)  │  │ (代码示例)  │  │ (HAL库专家) │  │ (提示词优化) │        │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘        │
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    ParallelAgent (并发抽取)                          │   │
│  │  同时运行多个 Extractor，充分利用 API 并发能力                        │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Capability Layer                                   │
│                                                                              │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │   Model     │  │    Tool     │  │   Memory    │  │  Knowledge  │        │
│  │  (多模型)   │  │  (工具集)   │  │  (记忆)     │  │  (知识库)   │        │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘        │
│                                                                              │
│  Models:                Tools:                Memory:                        │
│  - GLM-4-Flash         - FileWriter          - Progress                     │
│  - GLM-Z1-Flash        - CodeExecutor        - ExtractedData                │
│  - DeepSeek            - MarkdownGen         - TopicTree                    │
│  - Qwen                - JSONValidator                                       │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 目录结构

```
knowledge_agent/
├── cmd/
│   └── main.go              # 入口
├── agent/
│   ├── agent.go             # Agent 接口
│   ├── llmagent/            # LLM Agent
│   ├── parallelagent/       # 并发 Agent
│   └── specialized/         # 专业 Agent
├── config/
│   └── config.go            # 配置（领域定义）
├── event/
│   └── event.go             # 事件系统
├── graph/
│   └── graph.go             # 图编排引擎
├── model/
│   ├── model.go             # Model 接口
│   └── zhipu/               # 智谱实现
├── runner/
│   └── runner.go            # 运行时
├── tool/
│   ├── tool.go              # Tool 接口
│   ├── file_writer.go       # 文件写入
│   └── code_executor.go     # 代码执行
├── knowledge_base/          # 输出目录
└── .github/
    └── workflows/           # GitHub Action
```

## 知识抽取流程

```
┌──────────┐     ┌──────────┐     ┌──────────┐     ┌──────────┐
│  Start   │────▶│  Plan    │────▶│ Extract  │────▶│ Validate │
│          │     │ Topics   │     │ Content  │     │ Quality  │
└──────────┘     └──────────┘     └──────────┘     └────┬─────┘
                                                        │
                      ┌─────────────────────────────────┘
                      │
                      ▼
              ┌──────────────┐     ┌──────────┐     ┌──────────┐
              │ Quality OK?  │─No─▶│ Refine   │────▶│ Validate │
              │              │     │          │     │          │
              └──────┬───────┘     └──────────┘     └──────────┘
                     │ Yes
                     ▼
              ┌──────────────┐     ┌──────────┐
              │    Write     │────▶│   End    │
              │   Output     │     │          │
              └──────────────┘     └──────────┘
```

## 使用方法

### 编译

```bash
go build -o knowledge-agent.exe ./cmd
```

### 运行

```bash
# 抽取所有领域
knowledge-agent.exe -domain all

# 抽取指定领域
knowledge-agent.exe -domain ai-application

# 指定输出目录
knowledge-agent.exe -output ./my_knowledge_base

# 指定每个主题的样本数
knowledge-agent.exe -samples 5

# 简单模式（不使用图编排）
knowledge-agent.exe -simple
```

### 命令行参数

| 参数       | 默认值             | 说明             |
| ---------- | ------------------ | ---------------- |
| `-domain`  | `all`              | 要抽取的领域 ID  |
| `-simple`  | `true`             | 使用简单模式     |
| `-output`  | `./knowledge_base` | 输出目录         |
| `-samples` | `3`                | 每个主题的样本数 |

## GitHub Action 集成

```yaml
# .github/workflows/knowledge-extract.yml
name: Knowledge Extraction
on:
  schedule:
    - cron: "0 2 * * *" # 每天凌晨2点
  workflow_dispatch:
    inputs:
      domain:
        description: "抽取领域"
        required: true
        default: "all"

jobs:
  extract:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Run Knowledge Agent
        run: ./knowledge-agent -domain ${{ inputs.domain }}
      - name: Commit Results
        run: |
          git add knowledge_base/
          git commit -m "Auto: Knowledge extraction $(date)"
          git push
```

## 输出格式

知识库按 `领域/主题.md` 组织:

```
knowledge_base/
├── AI应用/
│   ├── LLM基础.md
│   ├── Prompt工程.md
│   └── RAG技术.md
├── 嵌入式开发/
│   ├── STM32基础.md
│   └── HAL库使用.md
└── ...
```

## 依赖

- Go 1.22+
- 智谱 API Key

## 配置

编辑 `config/config.go` 修改:

- `ZhipuAPIKey`: API Key
- `Model`: 模型名称
- `KnowledgeDomains`: 知识领域定义
