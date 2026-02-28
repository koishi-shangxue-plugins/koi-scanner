package scanner

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

// DetectorConfig 检测器配置
type DetectorConfig struct {
	Timeout    time.Duration // 页面加载超时时间
	WaitTime   time.Duration // 等待页面渲染时间
	MaxRetries int           // 最大重试次数
	UserAgent  string        // 自定义User-Agent
	ProxyURL   string        // 代理地址 (例如: http://127.0.0.1:7897)
}

// DefaultDetectorConfig 默认配置
func DefaultDetectorConfig() *DetectorConfig {
	return &DetectorConfig{
		Timeout:    30 * time.Second,
		WaitTime:   5 * time.Second,
		MaxRetries: 3,
		UserAgent:  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
	}
}

// ScanResult 扫描结果
type ScanResult struct {
	URL          string    `json:"url"`
	HasAuth      bool      `json:"has_auth"`
	IsAccessible bool      `json:"is_accessible"`
	Error        string    `json:"error,omitempty"`
	ResponseTime int64     `json:"response_time_ms"`
	ScannedAt    time.Time `json:"scanned_at"`
}

// Detector Koishi WebUI检测器
type Detector struct {
	config *DetectorConfig
}

// NewDetector 创建新的检测器
func NewDetector(config *DetectorConfig) *Detector {
	if config == nil {
		config = DefaultDetectorConfig()
	}
	return &Detector{config: config}
}

// CheckAuth 检测指定URL的Koishi WebUI是否开启了auth插件
func (d *Detector) CheckAuth(baseURL string) (*ScanResult, error) {
	startTime := time.Now()
	result := &ScanResult{
		URL:       baseURL,
		ScannedAt: startTime,
	}

	// 确保URL格式正确
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		baseURL = "https://" + baseURL
	}
	loginURL := strings.TrimSuffix(baseURL, "/") + "/login"

	// 创建chromedp上下文
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.UserAgent(d.config.UserAgent),
	)

	// 如果配置了代理，添加代理选项
	if d.config.ProxyURL != "" {
		opts = append(opts, chromedp.ProxyServer(d.config.ProxyURL))
	}

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	// 设置超时
	ctx, cancel = context.WithTimeout(ctx, d.config.Timeout)
	defer cancel()

	var pageHTML string
	var finalURL string

	// 访问/login路由
	err := chromedp.Run(ctx,
		chromedp.Navigate(loginURL),
		chromedp.Sleep(d.config.WaitTime), // 等待页面渲染
		chromedp.Location(&finalURL),
		chromedp.OuterHTML("html", &pageHTML),
	)

	result.ResponseTime = time.Since(startTime).Milliseconds()

	if err != nil {
		result.IsAccessible = false
		result.Error = fmt.Sprintf("访问失败: %v", err)
		return result, nil
	}

	result.IsAccessible = true

	// 检查是否包含"用户密码登录"文本
	if strings.Contains(pageHTML, "用户密码登录") {
		result.HasAuth = true
	} else {
		result.HasAuth = false
	}

	return result, nil
}

// BatchCheck 批量检测多个URL
func (d *Detector) BatchCheck(urls []string) []*ScanResult {
	results := make([]*ScanResult, 0, len(urls))

	for _, url := range urls {
		result, err := d.CheckAuth(url)
		if err != nil {
			result = &ScanResult{
				URL:          url,
				IsAccessible: false,
				Error:        err.Error(),
				ScannedAt:    time.Now(),
			}
		}
		results = append(results, result)

		// 避免请求过快
		time.Sleep(2 * time.Second)
	}

	return results
}
