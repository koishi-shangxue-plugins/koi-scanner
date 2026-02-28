package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/koishi-shangxue-plugins/koi-scanner/scanner"
)

func main() {
	// 命令行参数
	maxPages := flag.Int("pages", 10, "最大搜索页数")
	timeout := flag.Duration("timeout", 30*time.Second, "页面加载超时时间")
	waitTime := flag.Duration("wait", 5*time.Second, "等待页面渲染时间")
	outputDir := flag.String("output", "results", "结果输出目录")
	testMode := flag.Bool("test", false, "测试模式：仅测试两个示例URL")
	proxyURL := flag.String("proxy", "", "代理地址 (例如: http://127.0.0.1:7897)")
	searchEngine := flag.String("engine", "all", "搜索引擎: google, bing, all")
	flag.Parse()

	fmt.Println("=== Koishi WebUI 安全扫描器 ===")
	fmt.Println()

	// 创建上下文，支持优雅退出
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 监听中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n收到中断信号，正在退出...")
		cancel()
	}()

	var urls []string

	if *testMode {
		// 测试模式：使用预定义的测试URL
		fmt.Println("运行测试模式...")
		urls = []string{
			"https://koishi.azimiao.com/",
			"http://115.190.5.24:15140/",
		}
		fmt.Printf("测试URL数量: %d\n\n", len(urls))
	} else {
		// 正常模式：从搜索引擎获取URL
		fmt.Println("开始搜索全网的Koishi WebUI...")

		urlSet := make(map[string]bool)

		// Google搜索
		if *searchEngine == "google" || *searchEngine == "all" {
			fmt.Println("\n使用Google搜索引擎...")
			googleConfig := scanner.DefaultGoogleSearchConfig()
			googleConfig.MaxPages = *maxPages
			googleConfig.ProxyURL = *proxyURL

			googleSearcher := scanner.NewGoogleSearcher(googleConfig)
			googleURLs, err := googleSearcher.Search(ctx)
			if err != nil {
				log.Printf("Google搜索失败: %v", err)
			} else {
				for _, u := range googleURLs {
					urlSet[u] = true
				}
			}
		}

		// Bing搜索
		if *searchEngine == "bing" || *searchEngine == "all" {
			fmt.Println("\n使用Bing搜索引擎...")
			bingConfig := scanner.DefaultBingSearchConfig()
			bingConfig.MaxPages = *maxPages
			bingConfig.ProxyURL = *proxyURL

			bingSearcher := scanner.NewBingSearcher(bingConfig)
			bingURLs, err := bingSearcher.Search(ctx)
			if err != nil {
				log.Printf("Bing搜索失败: %v", err)
			} else {
				for _, u := range bingURLs {
					urlSet[u] = true
				}
			}
		}

		// 转换为切片
		for u := range urlSet {
			urls = append(urls, u)
		}

		fmt.Printf("\n搜索完成，共发现 %d 个潜在的Koishi WebUI\n\n", len(urls))
	}

	if len(urls) == 0 {
		fmt.Println("未发现任何URL，退出")
		return
	}

	// 创建检测器
	detectorConfig := scanner.DefaultDetectorConfig()
	detectorConfig.Timeout = *timeout
	detectorConfig.WaitTime = *waitTime
	detectorConfig.ProxyURL = *proxyURL
	detector := scanner.NewDetector(detectorConfig)

	// 开始检测
	fmt.Println("开始检测Auth插件状态...")
	fmt.Println("----------------------------------------")

	results := make([]*scanner.ScanResult, 0, len(urls))
	for i, url := range urls {
		select {
		case <-ctx.Done():
			fmt.Println("\n检测被中断")
			goto REPORT
		default:
		}

		fmt.Printf("[%d/%d] 检测: %s\n", i+1, len(urls), url)
		result, err := detector.CheckAuth(url)
		if err != nil {
			log.Printf("检测失败: %v", err)
			continue
		}

		results = append(results, result)

		// 输出检测结果
		if !result.IsAccessible {
			fmt.Printf("  ❌ 无法访问 (%s)\n", result.Error)
		} else if result.HasAuth {
			fmt.Printf("  ✅ 已开启Auth (响应时间: %dms)\n", result.ResponseTime)
		} else {
			fmt.Printf("  ⚠️  未开启Auth - 危险！(响应时间: %dms)\n", result.ResponseTime)
		}

		// 避免请求过快
		time.Sleep(2 * time.Second)
	}

REPORT:
	fmt.Println("\n----------------------------------------")
	fmt.Println("检测完成，生成报告...")

	// 生成报告
	reporter := scanner.NewReporter(*outputDir)
	reporter.PrintReport(results)

	// 保存结果
	if err := reporter.SaveResults(results); err != nil {
		log.Printf("保存结果失败: %v", err)
	}

	if err := reporter.SaveReport(results); err != nil {
		log.Printf("保存报告失败: %v", err)
	}

	fmt.Println("\n扫描任务完成！")
}
