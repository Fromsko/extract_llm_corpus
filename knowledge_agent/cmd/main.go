package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"knowledge-agent/config"
	"knowledge-agent/runner"
)

func main() {
	// 命令行参数
	var (
		domain    string
		simple    bool
		outputDir string
		samples   int
	)

	flag.StringVar(&domain, "domain", "all", "要抽取的领域 (all 或具体领域ID)")
	flag.BoolVar(&simple, "simple", true, "使用简单模式（不使用图编排）")
	flag.StringVar(&outputDir, "output", "./knowledge_base", "输出目录")
	flag.IntVar(&samples, "samples", 3, "每个主题的样本数")
	flag.Parse()

	// 更新配置
	cfg := config.DefaultConfig
	cfg.Output.BaseDir = outputDir
	cfg.Extract.MaxSamplesPerTopic = samples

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

	// 选择领域
	var domains []config.Domain
	if domain == "all" {
		domains = config.KnowledgeDomains
	} else {
		for _, d := range config.KnowledgeDomains {
			if d.ID == domain {
				domains = append(domains, d)
				break
			}
		}
		if len(domains) == 0 {
			fmt.Printf("❌ 未找到领域: %s\n", domain)
			fmt.Println("可用领域:")
			for _, d := range config.KnowledgeDomains {
				fmt.Printf("  - %s: %s\n", d.ID, d.Name)
			}
			os.Exit(1)
		}
	}

	// 创建运行器
	r := runner.NewRunner(cfg)

	// 运行
	var err error
	if simple {
		err = r.SimpleExtract(ctx, domains)
	} else {
		err = r.Run(ctx, domains)
	}

	if err != nil {
		fmt.Printf("❌ 运行失败: %v\n", err)
		os.Exit(1)
	}
}
