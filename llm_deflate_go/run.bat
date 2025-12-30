@echo off
echo Building...
go build -o llm-deflate.exe .
if %errorlevel% neq 0 (
    echo Build failed!
    pause
    exit /b 1
)

echo Running...
llm-deflate.exe
pause
