package scanner

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// BingSearchConfig Bing搜索配置
type BingSearchConfig struct {
	Query          string
	MaxPages       int
	ResultsPerPage int
	Delay          time.Duration
	UserAgent      string
	ProxyURL       string
}

// DefaultBingSearchConfig 默认Bing搜索配置
func DefaultBingSearchConfig() *BingSearchConfig {
	return &BingSearchConfig{
		Query:          `intitle:"Koishi 控制台" -site:koishi.chat -site:koishi.js.org -site:koishi.xyz -site:github.com -site:cloudsmith.com -site:npmjs.com -site:yarnpkg.com -site:adobe.com -site:cyans.me -site:hub.docker.com -site:zh.wikipedia.org -site:socket.dev -site:lapis.cafe -site:kubernetes.io -site:account.aliyun.com -site:al-enterprise.com -site:docs.aws.amazon.com -site:dell.com -site:support.apple.com -site:developers.google.com -site:partner.microsoft.com -site:github-zh.com`,
		MaxPages:       10,
		ResultsPerPage: 10,
		Delay:          3 * time.Second,
		UserAgent:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
	}
}

// BingSearcher Bing搜索爬虫
type BingSearcher struct {
	config *BingSearchConfig
	client *http.Client
}

// NewBingSearcher 创建新的Bing搜索器
func NewBingSearcher(config *BingSearchConfig) *BingSearcher {
	if config == nil {
		config = DefaultBingSearchConfig()
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	if config.ProxyURL != "" {
		proxyURL, err := url.Parse(config.ProxyURL)
		if err == nil {
			client.Transport = &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			}
			fmt.Printf("Bing搜索使用代理: %s\n", config.ProxyURL)
		} else {
			fmt.Printf("警告: Bing代理URL解析失败: %v\n", err)
		}
	}

	return &BingSearcher{
		config: config,
		client: client,
	}
}

// Search 执行Bing搜索并返回发现的URL列表
func (b *BingSearcher) Search(ctx context.Context) ([]string, error) {
	var allURLs []string
	urlSet := make(map[string]bool)

	for page := 0; page < b.config.MaxPages; page++ {
		first := page*b.config.ResultsPerPage + 1
		searchURL := b.buildSearchURL(first)

		urls, err := b.fetchSearchResults(ctx, searchURL)
		if err != nil {
			fmt.Printf("警告: Bing第%d页搜索失败: %v\n", page+1, err)
			continue
		}

		for _, u := range urls {
			if !urlSet[u] {
				urlSet[u] = true
				allURLs = append(allURLs, u)
			}
		}

		fmt.Printf("Bing已搜索第%d页，发现%d个新URL，总计%d个\n", page+1, len(urls), len(allURLs))

		if page < b.config.MaxPages-1 {
			time.Sleep(b.config.Delay)
		}
	}

	return allURLs, nil
}

// buildSearchURL 构建Bing搜索URL
func (b *BingSearcher) buildSearchURL(first int) string {
	params := url.Values{}
	params.Set("q", b.config.Query)
	params.Set("first", fmt.Sprintf("%d", first))
	params.Set("count", fmt.Sprintf("%d", b.config.ResultsPerPage))
	return "https://www.bing.com/search?" + params.Encode()
}

// fetchSearchResults 获取Bing搜索结果
func (b *BingSearcher) fetchSearchResults(ctx context.Context, searchURL string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", b.config.UserAgent)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

	resp, err := b.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return b.parseSearchResults(resp.Body)
}

// parseSearchResults 解析Bing搜索结果页面
func (b *BingSearcher) parseSearchResults(body io.Reader) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, err
	}

	var urls []string
	urlRegex := regexp.MustCompile(`^https?://[^/]+`)

	// Bing搜索结果的选择器
	doc.Find("li.b_algo h2 a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists || !strings.HasPrefix(href, "http") {
			return
		}

		// 提取基础URL（去除路径）
		if matches := urlRegex.FindString(href); matches != "" {
			urls = append(urls, matches)
		}
	})

	return urls, nil
}
