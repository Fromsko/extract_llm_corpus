@echo off
echo Building Knowledge Agent...
cd /d %~dp0
go build -o knowledge-agent.exe ./cmd

if %errorlevel% neq 0 (
    echo Build failed!
    pause
    exit /b 1
)

echo.
echo Running Knowledge Agent...
echo.

REM 默认参数
set DOMAIN=all
set SAMPLES=3

REM 解析命令行参数
:parse_args
if "%~1"=="" goto run
if "%~1"=="-domain" (
    set DOMAIN=%~2
    shift
    shift
    goto parse_args
)
if "%~1"=="-samples" (
    set SAMPLES=%~2
    shift
    shift
    goto parse_args
)
shift
goto parse_args

:run
knowledge-agent.exe -domain %DOMAIN% -samples %SAMPLES% -simple

pause
