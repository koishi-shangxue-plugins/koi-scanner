# koi-scanner

Koishi WebUI 安全扫描器 - 用于检测全网暴露的 Koishi WebUI 是否开启了 auth 插件

已完成 Koishi WebUI 安全扫描工具的开发，包含 Google 和 Bing 双搜索引擎支持！

## 🚀 使用方法

### 测试模式

```bash
koi-scanner.exe -test -proxy http://127.0.0.1:7897
```

### 全网扫描

```bash
# 使用所有搜索引擎（默认）
koi-scanner.exe -proxy http://127.0.0.1:7897 -engine all

# 仅使用 Google
koi-scanner.exe -proxy http://127.0.0.1:7897 -engine google

# 仅使用 Bing
koi-scanner.exe -proxy http://127.0.0.1:7897 -engine bing
```

## 📊 命令行参数

| 参数       | 说明                       | 默认值  |
| ---------- | -------------------------- | ------- |
| `-test`    | 测试模式                   | false   |
| `-proxy`   | 代理地址                   | 空      |
| `-engine`  | 搜索引擎 (google/bing/all) | all     |
| `-pages`   | 最大搜索页数               | 10      |
| `-timeout` | 页面加载超时               | 30s     |
| `-wait`    | 等待页面渲染               | 5s      |
| `-output`  | 结果输出目录               | results |
