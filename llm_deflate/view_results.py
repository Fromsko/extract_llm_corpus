"""查看抽取结果"""

import json
import os
from collections import Counter

OUTPUT_FILE = "./extracted_data/programming_knowledge.jsonl"

def view_results():
    if not os.path.exists(OUTPUT_FILE):
        print("❌ 还没有抽取结果，请先运行 extractor.py")
        return
    
    samples = []
    with open(OUTPUT_FILE, 'r', encoding='utf-8') as f:
        for line in f:
            if line.strip():
                samples.append(json.loads(line))
    
    print(f"\n📊 抽取统计")
    print("=" * 50)
    print(f"总样本数: {len(samples)}")
    
    # 主题分布
    topics = Counter(s.get('topic', '').split(' - ')[0] for s in samples)
    print(f"\n主题分布:")
    for topic, count in topics.most_common():
        print(f"  {topic}: {count}")
    
    # 难度分布
    difficulties = Counter(s.get('difficulty', 'unknown') for s in samples)
    print(f"\n难度分布:")
    for diff, count in difficulties.items():
        print(f"  {diff}: {count}")
    
    # 解析成功率
    failed = sum(1 for s in samples if s.get('parse_failed'))
    print(f"\n解析成功率: {(len(samples)-failed)/len(samples)*100:.1f}%")
    
    # 显示样本示例
    print("\n" + "=" * 50)
    print("📝 样本示例 (前3条)")
    print("=" * 50)
    
    for i, sample in enumerate(samples[:3]):
        print(f"\n--- 样本 {i+1} ---")
        print(f"主题: {sample.get('topic')}")
        print(f"问题: {sample.get('question', '')[:100]}...")
        print(f"难度: {sample.get('difficulty')}")
        print(f"标签: {sample.get('tags')}")

if __name__ == "__main__":
    view_results()
