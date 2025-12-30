package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"llm-deflate-go/config"
	"llm-deflate-go/extractor"
)

func main() {
	// 创建可取消的 context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 监听中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n\n⚠️ 收到中断信号，正在优雅退出...")
		cancel()
	}()

	// 创建引擎
	engine, err := extractor.NewEngine(config.DefaultConfig)
	if err != nil {
		fmt.Printf("❌ 创建引擎失败: %v\n", err)
		os.Exit(1)
	}

	// 运行抽取
	if err := engine.Run(ctx, config.KnowledgeDomains); err != nil {
		fmt.Printf("❌ 抽取失败: %v\n", err)
		os.Exit(1)
	}
}
