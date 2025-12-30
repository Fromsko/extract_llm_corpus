# 🧠 Extract LLM Corpus

[English](./README.md) | [中文](./README_zh.md)

LLM-based knowledge extraction toolkit for generating structured programming domain corpus.

## Introduction

This project provides multiple knowledge extraction solutions that leverage LLM's internal knowledge to generate high-quality programming Q&A, code examples, and technical documentation for building domain knowledge bases or fine-tuning datasets.

## 📁 Project Structure

```
extract_llm_corpus/
├── llm_deflate/           # Python version - Local model extraction
├── llm_deflate_go/        # Go version - API concurrent extraction
├── knowledge_agent/       # Agent version - Multi-agent collaborative extraction
└── data/                  # Extracted datasets
```

## 🛠️ Tools

### llm_deflate (Python)

Knowledge extraction using local quantized models, suitable for GPU environments.

- 4-bit quantization support, runs on 8GB VRAM
- Recursive subtopic expansion for deep knowledge mining
- JSONL output format

### llm_deflate_go (Go)

High-performance API concurrent extraction engine for large-scale extraction.

- Multi-model concurrency (GLM-4-Flash, GLM-Z1-Flash, etc.)
- Continuous extraction mode with auto knowledge base expansion
- Structured storage: `category/domain/topic.jsonl`

### knowledge_agent (Go)

Intelligent extraction system based on multi-agent collaboration.

- Planner → Extractor → Validator → Writer pipeline
- GitHub Action support for scheduled auto-extraction
- Markdown format knowledge base output

## 📊 Dataset

Extracted datasets are located in the `data/` directory:

```
data/
└── 编程语言/
    ├── C语言/
    ├── Go语言/
    ├── JavaScript/
    ├── Python/
    └── Rust/
```

👉 View full dataset: [data/编程语言](./data/编程语言)

## 🚀 Quick Start

### Python Version

```bash
cd llm_deflate
pip install -r requirements.txt
python extractor.py
```

### Go Version

```bash
cd llm_deflate_go
# Configure API Key in config/config.go
go run .
```

### Agent Version

```bash
cd knowledge_agent
# Configure API Key in config/config.go
go run ./cmd
```

## 📝 Output Format

### JSONL Format (llm_deflate_go)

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

### Markdown Format (knowledge_agent)

Knowledge documents organized by `domain/topic.md`.

## 🔧 Requirements

- Python 3.10+ / Go 1.22+
- Zhipu API Key (for API versions)
- CUDA GPU (for local model version)

## 📄 License

[MIT](./LICENSE)
