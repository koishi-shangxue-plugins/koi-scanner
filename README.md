# koi-scanner

Koishi WebUI 安全扫描器 - 用于检测全网暴露的 Koishi WebUI 是否开启了 auth 插件

## 📋 项目简介

这是一个用 Go 语言编写的安全扫描工具，专门用于发现和检测暴露在公网上的 Koishi WebUI 实例，并判断它们是否开启了 auth 插件。

很多 Koishi 用户在公网部署 WebUI 时没有开启 auth 插件，导致控制台直接暴露在公网上，存在严重的安全风险。本工具可以帮助发现这些存在安全隐患的实例。

## ✨ 功能特性

- 🔍 **全网搜索**: 通过 Google 搜索引擎自动发现暴露的 Koishi WebUI
- 🛡️ **安全检测**: 自动检测 WebUI 是否开启了 auth 插件
- 📊 **详细报告**: 生成 JSON 和文本格式的扫描报告
- ⚡ **高性能**: 使用 Go 语言和 headless Chrome 实现高效扫描
- 🎯 **智能识别**: 通过访问 `/login` 路由并检测"用户密码登录"文本来判断
- ⏱️ **容错机制**: 充足的网络延迟时间，适应不同网络环境

## 🔧 工作原理

1. **搜索阶段**: 使用 Google 搜索特定关键词发现潜在的 Koishi WebUI
2. **检测阶段**: 对每个发现的 URL 执行以下检测：
   - 访问 `{URL}/login` 路由
   - 等待页面完全加载（默认 5 秒）
   - 检查页面是否包含"用户密码登录"文本
3. **判断逻辑**:
   - ✅ **已开启 Auth**: 能访问 `/login` 且包含"用户密码登录"文本
   - ⚠️ **未开启 Auth**: 访问 `/login` 被重定向到首页，无法找到登录文本
   - ❌ **无法访问**: 网络错误或站点不可用

## 📦 安装

### 前置要求

- Go 1.21 或更高版本
- Chrome/Chromium 浏览器（用于 headless 模式）

### 克隆项目

```bash
git clone https://github.com/koishi-shangxue-plugins/koi-scanner.git
cd koi-scanner
```

### 安装依赖

```bash
go mod tidy
```

### 编译

```bash
go build -o koi-scanner main.go
```

## 🚀 使用方法

### 测试模式

使用预定义的测试 URL 快速验证功能：

```bash
# Windows
koi-scanner.exe -test

# Linux/Mac
./koi-scanner -test
```

测试 URL：
- ✅ 已开启 Auth: https://koishi.azimiao.com/
- ⚠️ 未开启 Auth: http://115.190.5.24:15140/

### 全网扫描模式

扫描全网的 Koishi WebUI：

```bash
# 使用默认参数
./koi-scanner

# 自定义参数
./koi-scanner -pages 20 -timeout 30s -wait 5s -output ./results
```

### 使用代理

如果你在中国大陆或其他需要代理访问 Google 的地区，可以配置代理：

```bash
# 使用代理进行测试
koi-scanner.exe -test -proxy http://127.0.0.1:7897

# 使用代理进行全网扫描
koi-scanner.exe -proxy http://127.0.0.1:7897 -pages 10
```

### 命令行参数

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `-test` | bool | false | 测试模式，仅测试两个示例 URL |
| `-pages` | int | 10 | 最大搜索页数 |
| `-timeout` | duration | 30s | 页面加载超时时间 |
| `-wait` | duration | 5s | 等待页面渲染时间 |
| `-output` | string | results | 结果输出目录 |
| `-proxy` | string | 空 | 代理地址 (例如: http://127.0.0.1:7897) |

## 📊 输出结果

扫描完成后会在输出目录生成两个文件：

1. **JSON 结果** (`scan_results_YYYYMMDD_HHMMSS.json`):
```json
[
  {
    "url": "https://example.com",
    "has_auth": true,
    "is_accessible": true,
    "response_time_ms": 1234,
    "scanned_at": "2026-02-28T09:40:00Z"
  }
]
```

2. **文本报告** (`scan_report_YYYYMMDD_HHMMSS.txt`):
```
=== Koishi WebUI 安全扫描报告 ===

扫描时间: 2026-02-28 17:40:00
总计扫描: 50 个站点

✅ 已开启Auth: 30
⚠️  未开启Auth (危险): 15
❌ 无法访问: 5

=== 未开启Auth的站点列表 ===
1. http://example1.com
2. http://example2.com
...
```

## 🛠️ 项目结构

```
koi-scanner/
├── main.go              # 主程序入口
├── go.mod               # Go 模块配置
├── go.sum               # 依赖锁定文件
├── scanner/             # 核心扫描模块
│   ├── detector.go      # WebUI 检测器
│   ├── searcher.go      # Google 搜索爬虫
│   └── reporter.go      # 结果报告生成器
└── results/             # 扫描结果输出目录
```

## 🔍 为什么使用 Google 搜索而不是扫描全网 IP？

### 方案对比

**方案一：扫描全网 IP（不推荐）**
- ❌ **效率极低**: IPv4 有 42 亿个地址，即使每秒扫描 1000 个 IP，也需要数月时间
- ❌ **资源消耗大**: 需要巨大的带宽和计算资源
- ❌ **法律风险**: 大规模端口扫描可能被视为攻击行为，违反相关法律法规
- ❌ **成功率低**: 大部分 IP 不会运行 Koishi，扫描效率极低
- ❌ **容易被封**: 会被 ISP 或防火墙识别并封禁

**方案二：Google 搜索（推荐）✅**
- ✅ **精准高效**: Google 已经索引了公开的网页，直接定位目标
- ✅ **合法合规**: 使用公开的搜索引擎，不涉及攻击行为
- ✅ **资源友好**: 只需要少量的 HTTP 请求
- ✅ **成功率高**: 通过特定关键词直接找到 Koishi WebUI
- ✅ **可控性强**: 可以灵活调整搜索范围和频率

### Google 搜索查询

工具使用以下 Google 搜索查询来发现 Koishi WebUI：

```
intitle:"Koishi 控制台" -site:koishi.chat -site:koishi.js.org -site:koishi.xyz -site:github.com -site:cloudsmith.com -site:npmjs.com -site:yarnpkg.com -site:adobe.com -site:cyans.me -site:hub.docker.com -site:zh.wikipedia.org -site:socket.dev -site:lapis.cafe -site:kubernetes.io -site:account.aliyun.com -site:al-enterprise.com -site:docs.aws.amazon.com -site:dell.com -site:support.apple.com -site:developers.google.com -site:partner.microsoft.com -site:github-zh.com
```

这个查询会：
- 搜索标题包含"Koishi 控制台"的页面
- 排除官方文档和包管理网站
- 只返回实际部署的 Koishi 实例

## ⚠️ 注意事项

1. **使用限制**: Google 可能会对频繁的搜索请求进行限制，建议合理设置搜索页数和延迟时间
2. **网络环境**: 需要能够访问 Google 搜索和目标网站
3. **资源消耗**: headless Chrome 会消耗一定的系统资源
4. **扫描速度**: 为避免对目标站点造成压力，每次检测之间有 2 秒延迟
5. **隐私保护**: 本工具仅用于安全检测，请勿用于恶意目的

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件

## 🔗 相关链接

- [Koishi 官网](https://koishi.chat/)
- [Koishi Auth 插件文档](https://koishi.chat/plugins/auth.html)

## 💡 使用建议

如果你发现自己的 Koishi WebUI 被扫描到且未开启 auth 插件，建议：

1. 立即安装并启用 `@koishijs/plugin-auth` 插件
2. 设置强密码
3. 考虑使用反向代理（如 Nginx）添加额外的访问控制
4. 定期检查访问日志

---

**免责声明**: 本工具仅用于安全研究和帮助 Koishi 用户提升安全意识，请勿用于任何非法用途。
