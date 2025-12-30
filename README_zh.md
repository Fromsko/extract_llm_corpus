# 🧠 Extract LLM Corpus

[English](./README.md) | [中文](./README_zh.md)

基于 LLM 的知识抽取工具集，从大语言模型中提取结构化的编程领域知识语料。

## 项目简介

本项目提供多种知识抽取方案，利用 LLM 的内在知识生成高质量的编程问答、代码示例和技术文档，用于构建领域知识库或微调数据集。

## 📁 项目结构

```
extract_llm_corpus/
├── llm_deflate/           # Python 版本 - 本地模型抽取
├── llm_deflate_go/        # Go 版本 - API 并发抽取
├── knowledge_agent/       # Agent 版本 - 多智能体协作抽取
└── data/                  # 已抽取的数据集
```

## 🛠️ 工具说明

### llm_deflate (Python)

使用本地量化模型进行知识抽取，适合有 GPU 的环境。

- 支持 4-bit 量化，8GB 显存可运行
- 递归扩展子主题，深度挖掘知识
- 输出 JSONL 格式

### llm_deflate_go (Go)

高性能 API 并发抽取引擎，适合大规模抽取。

- 多模型并发（GLM-4-Flash、GLM-Z1-Flash 等）
- 持续抽取模式，自动扩充知识库
- 按 `分类/领域/主题.jsonl` 结构化存储

### knowledge_agent (Go)

基于多 Agent 协作的智能抽取系统。

- Planner → Extractor → Validator → Writer 流水线
- 支持 GitHub Action 定时自动抽取
- 输出 Markdown 格式知识库

## 📊 数据集

已抽取的数据集位于 `data/` 目录：

```
data/
└── 编程语言/
    ├── C语言/
    ├── Go语言/
    ├── JavaScript/
    ├── Python/
    └── Rust/
```

👉 查看完整数据集：[data/编程语言](./data/编程语言)

## 🚀 快速开始

### Python 版本

```bash
cd llm_deflate
pip install -r requirements.txt
python extractor.py
```

### Go 版本

```bash
cd llm_deflate_go
# 配置 API Key: config/config.go
go run .
```

### Agent 版本

```bash
cd knowledge_agent
# 配置 API Key: config/config.go
go run ./cmd
```

## 📝 输出格式

### JSONL 格式 (llm_deflate_go)

```json
{
  "id": "uuid",
  "domain": "Go语言",
  "category": "编程语言",
  "topic": "并发编程",
  "task_type": "qa",
  "question": "...",
  "answer": "...",
  "model": "glm-4-flash"
}
```

### Markdown 格式 (knowledge_agent)

按 `领域/主题.md` 组织的知识文档。

## 🔧 依赖

- Python 3.10+ / Go 1.22+
- 智谱 API Key（API 版本）
- CUDA GPU（本地模型版本）

## 📄 License

[MIT](./LICENSE)
