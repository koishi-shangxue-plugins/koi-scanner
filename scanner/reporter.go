package scanner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Reporter 结果报告器
type Reporter struct {
	outputDir string
}

// NewReporter 创建新的报告器
func NewReporter(outputDir string) *Reporter {
	return &Reporter{outputDir: outputDir}
}

// SaveResults 保存扫描结果到JSON文件
func (r *Reporter) SaveResults(results []*ScanResult) error {
	if err := os.MkdirAll(r.outputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	timestamp := time.Now().Format("20060102_150405")
	filename := filepath.Join(r.outputDir, fmt.Sprintf("scan_results_%s.json", timestamp))

	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化结果失败: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	fmt.Printf("结果已保存到: %s\n", filename)
	return nil
}

// GenerateReport 生成可读的报告
func (r *Reporter) GenerateReport(results []*ScanResult) string {
	var report string
	report += "=== Koishi WebUI 安全扫描报告 ===\n\n"
	report += fmt.Sprintf("扫描时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	report += fmt.Sprintf("总计扫描: %d 个站点\n\n", len(results))

	var vulnerable, safe, inaccessible int
	var vulnerableURLs []string

	for _, result := range results {
		if !result.IsAccessible {
			inaccessible++
		} else if !result.HasAuth {
			vulnerable++
			vulnerableURLs = append(vulnerableURLs, result.URL)
		} else {
			safe++
		}
	}

	report += fmt.Sprintf("✅ 已开启Auth: %d\n", safe)
	report += fmt.Sprintf("⚠️  未开启Auth (危险): %d\n", vulnerable)
	report += fmt.Sprintf("❌ 无法访问: %d\n\n", inaccessible)

	if len(vulnerableURLs) > 0 {
		report += "=== 未开启Auth的站点列表 ===\n"
		for i, url := range vulnerableURLs {
			report += fmt.Sprintf("%d. %s\n", i+1, url)
		}
	}

	return report
}

// PrintReport 打印报告到控制台
func (r *Reporter) PrintReport(results []*ScanResult) {
	fmt.Println(r.GenerateReport(results))
}

// SaveReport 保存文本报告
func (r *Reporter) SaveReport(results []*ScanResult) error {
	if err := os.MkdirAll(r.outputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	timestamp := time.Now().Format("20060102_150405")
	filename := filepath.Join(r.outputDir, fmt.Sprintf("scan_report_%s.txt", timestamp))

	report := r.GenerateReport(results)
	if err := os.WriteFile(filename, []byte(report), 0644); err != nil {
		return fmt.Errorf("写入报告失败: %w", err)
	}

	fmt.Printf("报告已保存到: %s\n", filename)
	return nil
}
