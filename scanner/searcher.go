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

// GoogleSearchConfig Google搜索配置
type GoogleSearchConfig struct {
	Query          string        // 搜索查询
	MaxPages       int           // 最大搜索页数
	ResultsPerPage int           // 每页结果数
	Delay          time.Duration // 请求延迟
	UserAgent      string        // User-Agent
	ProxyURL       string        // 代理地址 (例如: http://127.0.0.1:7897)
}

// DefaultGoogleSearchConfig 默认搜索配置
func DefaultGoogleSearchConfig() *GoogleSearchConfig {
	return &GoogleSearchConfig{
		Query:          `intitle:"Koishi 控制台" -site:koishi.chat -site:koishi.js.org -site:koishi.xyz -site:github.com -site:cloudsmith.com -site:npmjs.com -site:yarnpkg.com -site:adobe.com -site:cyans.me -site:hub.docker.com -site:zh.wikipedia.org -site:socket.dev -site:lapis.cafe -site:kubernetes.io -site:account.aliyun.com -site:al-enterprise.com -site:docs.aws.amazon.com -site:dell.com -site:support.apple.com -site:developers.google.com -site:partner.microsoft.com -site:github-zh.com`,
		MaxPages:       10,
		ResultsPerPage: 10,
		Delay:          3 * time.Second,
		UserAgent:      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
	}
}

// GoogleSearcher Google搜索爬虫
type GoogleSearcher struct {
	config *GoogleSearchConfig
	client *http.Client
}

// NewGoogleSearcher 创建新的搜索器
func NewGoogleSearcher(config *GoogleSearchConfig) *GoogleSearcher {
	if config == nil {
		config = DefaultGoogleSearchConfig()
	}

	// 创建HTTP客户端
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// 如果配置了代理，则使用代理
	if config.ProxyURL != "" {
		proxyURL, err := url.Parse(config.ProxyURL)
		if err == nil {
			client.Transport = &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			}
			fmt.Printf("使用代理: %s\n", config.ProxyURL)
		} else {
			fmt.Printf("警告: 代理URL解析失败: %v\n", err)
		}
	}

	return &GoogleSearcher{
		config: config,
		client: client,
	}
}

// Search 执行Google搜索并返回发现的URL列表
func (g *GoogleSearcher) Search(ctx context.Context) ([]string, error) {
	var allURLs []string
	urlSet := make(map[string]bool)

	for page := 0; page < g.config.MaxPages; page++ {
		start := page * g.config.ResultsPerPage
		searchURL := g.buildSearchURL(start)

		urls, err := g.fetchSearchResults(ctx, searchURL)
		if err != nil {
			fmt.Printf("警告: 第%d页搜索失败: %v\n", page+1, err)
			continue
		}

		for _, u := range urls {
			if !urlSet[u] {
				urlSet[u] = true
				allURLs = append(allURLs, u)
			}
		}

		fmt.Printf("已搜索第%d页，发现%d个新URL，总计%d个\n", page+1, len(urls), len(allURLs))

		if page < g.config.MaxPages-1 {
			time.Sleep(g.config.Delay)
		}
	}

	return allURLs, nil
}

// buildSearchURL 构建Google搜索URL
func (g *GoogleSearcher) buildSearchURL(start int) string {
	params := url.Values{}
	params.Set("q", g.config.Query)
	params.Set("start", fmt.Sprintf("%d", start))
	params.Set("num", fmt.Sprintf("%d", g.config.ResultsPerPage))
	return "https://www.google.com/search?" + params.Encode()
}

// fetchSearchResults 获取搜索结果
func (g *GoogleSearcher) fetchSearchResults(ctx context.Context, searchURL string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", g.config.UserAgent)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return g.parseSearchResults(resp.Body)
}

// parseSearchResults 解析搜索结果页面
func (g *GoogleSearcher) parseSearchResults(body io.Reader) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, err
	}

	var urls []string
	urlRegex := regexp.MustCompile(`^https?://[^/]+`)

	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		if strings.HasPrefix(href, "/url?q=") {
			parsedURL, err := url.Parse(href)
			if err != nil {
				return
			}
			actualURL := parsedURL.Query().Get("q")
			if actualURL != "" && strings.HasPrefix(actualURL, "http") {
				if matches := urlRegex.FindString(actualURL); matches != "" {
					urls = append(urls, matches)
				}
			}
		}
	})

	return urls, nil
}
