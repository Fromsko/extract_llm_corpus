"""LLM知识抽取器 - 编程领域"""

import json
import os
import random
from datetime import datetime
from tqdm import tqdm

import torch
from transformers import AutoModelForCausalLM, AutoTokenizer, BitsAndBytesConfig

from config import (
    MODEL_NAME, MAX_SAMPLES_PER_TOPIC, MAX_SUBTOPICS,
    MAX_DEPTH, MAX_NEW_TOKENS, OUTPUT_DIR, OUTPUT_FILE,
    PROGRAMMING_TOPICS
)


class LLMDeflate:
    """LLM知识解压器"""
    
    def __init__(self):
        print(f"正在加载模型: {MODEL_NAME}")
        print("使用 4-bit 量化以适配 8GB 显存...")
        
        self.tokenizer = AutoTokenizer.from_pretrained(
            MODEL_NAME, 
            trust_remote_code=True
        )
        
        # 4-bit 量化配置，大幅减少显存占用
        quantization_config = BitsAndBytesConfig(
            load_in_4bit=True,
            bnb_4bit_compute_dtype=torch.float16,
            bnb_4bit_use_double_quant=True,
            bnb_4bit_quant_type="nf4"
        )
        
        self.model = AutoModelForCausalLM.from_pretrained(
            MODEL_NAME,
            quantization_config=quantization_config,
            device_map="auto",
            trust_remote_code=True
        )
        self.model.eval()
        print("模型加载完成!")
        
        os.makedirs(OUTPUT_DIR, exist_ok=True)
        self.output_path = os.path.join(OUTPUT_DIR, OUTPUT_FILE)
        self.extracted_count = 0
    
    def generate(self, prompt: str, max_tokens: int = MAX_NEW_TOKENS) -> str:
        """生成文本"""
        messages = [{"role": "user", "content": prompt}]
        text = self.tokenizer.apply_chat_template(
            messages, tokenize=False, add_generation_prompt=True
        )
        inputs = self.tokenizer(text, return_tensors="pt").to(self.model.device)
        
        with torch.no_grad():
            outputs = self.model.generate(
                **inputs,
                max_new_tokens=max_tokens,
                temperature=0.7,
                top_p=0.9,
                do_sample=True,
                pad_token_id=self.tokenizer.eos_token_id
            )
        
        response = self.tokenizer.decode(
            outputs[0][inputs['input_ids'].shape[1]:], 
            skip_special_tokens=True
        )
        return response.strip()

    def expand_subtopics(self, topic: str, description: str) -> list:
        """扩展子主题"""
        prompt = f"""你是一个编程领域专家。请为以下主题生成{MAX_SUBTOPICS}个具体的子主题。

主题: {topic}
描述: {description}

要求:
1. 子主题要具体、可操作
2. 覆盖该领域的核心知识点
3. 每个子主题一行，格式: 子主题名称 | 简短描述

只输出子主题列表，不要其他内容。"""

        response = self.generate(prompt, max_tokens=512)
        subtopics = []
        
        for line in response.strip().split('\n'):
            line = line.strip()
            if not line or line.startswith('#'):
                continue
            # 清理序号
            for prefix in ['- ', '* ', '1.', '2.', '3.', '4.', '5.']:
                if line.startswith(prefix):
                    line = line[len(prefix):].strip()
                    break
            
            if '|' in line:
                parts = line.split('|', 1)
                name = parts[0].strip()
                desc = parts[1].strip() if len(parts) > 1 else name
            else:
                name = line
                desc = line
            
            if name:
                subtopics.append({"name": name, "description": desc})
        
        return subtopics[:MAX_SUBTOPICS]

    def generate_qa_pair(self, topic: str, subtopic: str, description: str) -> dict:
        """生成问答对"""
        prompt = f"""你是一个资深程序员和技术面试官。请基于以下主题创建一个高质量的编程问答。

领域: {topic}
具体主题: {subtopic}
描述: {description}

请生成一个具有挑战性的技术问题和详细解答。输出格式如下（严格遵循JSON格式）:

{{
    "question": "具体的技术问题",
    "answer": "详细的解答，包含代码示例（如适用）",
    "reasoning": "解题思路和关键知识点",
    "difficulty": "easy/medium/hard",
    "tags": ["标签1", "标签2"]
}}

只输出JSON，不要其他内容。"""

        response = self.generate(prompt)
        
        # 尝试解析JSON
        try:
            # 提取JSON部分
            start = response.find('{')
            end = response.rfind('}') + 1
            if start != -1 and end > start:
                json_str = response[start:end]
                data = json.loads(json_str)
                data["topic"] = topic
                data["subtopic"] = subtopic
                data["source_model"] = MODEL_NAME
                data["extracted_at"] = datetime.now().isoformat()
                return data
        except json.JSONDecodeError:
            pass
        
        # 解析失败，返回原始格式
        return {
            "topic": topic,
            "subtopic": subtopic,
            "question": f"关于{subtopic}的问题",
            "answer": response,
            "reasoning": "",
            "difficulty": "medium",
            "tags": [topic, subtopic],
            "source_model": MODEL_NAME,
            "extracted_at": datetime.now().isoformat(),
            "parse_failed": True
        }

    def save_sample(self, sample: dict):
        """保存单个样本到JSONL文件"""
        with open(self.output_path, 'a', encoding='utf-8') as f:
            f.write(json.dumps(sample, ensure_ascii=False) + '\n')
        self.extracted_count += 1

    def extract_topic(self, topic: str, description: str, depth: int = 0):
        """递归抽取主题知识"""
        print(f"\n{'  ' * depth}📚 处理主题: {topic}")
        
        # 生成当前主题的问答对
        for i in range(MAX_SAMPLES_PER_TOPIC):
            try:
                sample = self.generate_qa_pair(topic, topic, description)
                self.save_sample(sample)
                print(f"{'  ' * depth}  ✅ 样本 {i+1}/{MAX_SAMPLES_PER_TOPIC}")
            except Exception as e:
                print(f"{'  ' * depth}  ❌ 生成失败: {e}")
        
        # 递归处理子主题
        if depth < MAX_DEPTH:
            subtopics = self.expand_subtopics(topic, description)
            for sub in subtopics:
                self.extract_topic(
                    f"{topic} - {sub['name']}", 
                    sub['description'], 
                    depth + 1
                )

    def run(self):
        """运行抽取流程"""
        print("=" * 60)
        print("🚀 LLM-Deflate 知识抽取器 - 编程领域")
        print(f"📦 模型: {MODEL_NAME}")
        print(f"📁 输出: {self.output_path}")
        print("=" * 60)
        
        # 清空或创建输出文件
        open(self.output_path, 'w').close()
        
        for topic_info in tqdm(PROGRAMMING_TOPICS, desc="主题进度"):
            self.extract_topic(topic_info["name"], topic_info["description"])
        
        print("\n" + "=" * 60)
        print(f"✨ 抽取完成! 共生成 {self.extracted_count} 条样本")
        print(f"📁 保存位置: {self.output_path}")
        print("=" * 60)


if __name__ == "__main__":
    extractor = LLMDeflate()
    extractor.run()
