@echo off
echo ========================================
echo LLM-Deflate 编程知识抽取器
echo ========================================

REM 检查Python
python --version >nul 2>&1
if errorlevel 1 (
    echo 错误: 未找到Python，请先安装Python
    pause
    exit /b 1
)

REM 安装依赖
echo 正在安装依赖...
pip install -r requirements.txt -q

REM 运行抽取
echo 开始抽取...
python extractor.py

pause
