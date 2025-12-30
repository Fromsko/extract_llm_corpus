"""配置文件"""

# 模型配置
MODEL_NAME = "Qwen/Qwen2.5-3B-Instruct"  # 约6GB，中英文都好

# 抽取配置
MAX_SAMPLES_PER_TOPIC = 5      # 每个主题生成的样本数
MAX_SUBTOPICS = 4              # 每个主题的子主题数
MAX_DEPTH = 3                  # 主题树深度
MAX_NEW_TOKENS = 1024          # 生成的最大token数

# 输出配置
OUTPUT_DIR = "./extracted_data"
OUTPUT_FILE = "programming_knowledge.jsonl"

# 编程领域主题种子
PROGRAMMING_TOPICS = [
    {
        "name": "Python",
        "description": "Python编程语言，包括语法、标准库、最佳实践"
    },
    {
        "name": "JavaScript",
        "description": "JavaScript编程，包括ES6+、Node.js、前端开发"
    },
    {
        "name": "数据结构与算法",
        "description": "常见数据结构和算法，复杂度分析，LeetCode题型"
    },
    {
        "name": "系统设计",
        "description": "分布式系统、微服务、数据库设计、缓存策略"
    },
    {
        "name": "DevOps",
        "description": "Docker、Kubernetes、CI/CD、云服务"
    },
    {
        "name": "数据库",
        "description": "SQL、NoSQL、数据库优化、事务处理"
    },
    {
        "name": "网络编程",
        "description": "HTTP、WebSocket、TCP/IP、API设计"
    },
    {
        "name": "安全",
        "description": "Web安全、加密、认证授权、常见漏洞"
    }
]
