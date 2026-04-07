# llms-build-go

构建和优化 LLM 文档工具 - Go 版本

一个高性能的 CLI 工具，用于将网站文档转换为 llms.txt 格式，专为大型语言模型优化。

## 特性

- **URL 转 llms.txt**：URL 一键转换为 llms.txt 格式
- **Generate**：从本地文档目录生成 llms.txt
- **Transform**：将 markdown 文件或 URL 转换为 LLM 友好格式
- **Bulk Transform**：批量转换目录下的所有 markdown 文件
- **Parse**：解析并显示 llms.txt 内容
- **Validate**：验证 llms.txt 格式规范
- **Compare**：对比内容大小（HTML vs Markdown）

## 安装

```bash
# 克隆仓库
git clone https://github.com/llms-build-go/llms.git
cd llms

# 构建
go build -o llms-build-go ./cmd/cli/

# 或直接运行
go run ./cmd/cli/main.go [command]
```

## 快速开始

### URL 转 llms.txt（一键）

```bash
# 将 URL 转换为 llms.txt
./llms-build-go url2llms -u https://www.bt.cn

# 显示详细输出
./llms-build-go url2llms -u https://www.bt.cn -v
```

### 从目录生成

```bash
# 从 docs 目录生成 llms.txt
./llms-build-go generate -d ./docs -o llms.txt

# 使用配置文件
./llms-build-go generate -c llms-build-go.yml
```

### 转换 Markdown

```bash
# 转换单个文件
./llms-build-go transform -d README.md -o README.llm.md

# 从 URL 转换
./llms-build-go transform -u https://example.com/page.html
```

### 批量转换

```bash
# 转换目录下所有 markdown 文件
./llms-build-go bulk-transform -d ./docs -s .llm

# 自定义后缀（默认：.llm）
./llms-build-go bulk-transform -d ./docs -s .llm
```

### 验证格式

```bash
# 验证 llms.txt
./llms-build-go validate -d llms.txt
```

### 解析内容

```bash
# 解析并显示 llms.txt 内容
./llms-build-go parse -d llms.txt -v
```

## 命令

| 命令 | 说明 |
|------|------|
| `url2llms` | URL 一键转换为 llms.txt |
| `generate` | 从文档目录生成 llms.txt |
| `transform` | 将 markdown 文件或 URL 转换为 LLM 友好格式 |
| `bulk-transform` | 批量转换目录下的 markdown 文件 |
| `parse` | 解析现有 llms.txt 文件 |
| `validate` | 验证 llms.txt 格式 |
| `compare` | 对比内容大小 |

## 参数

| 参数 | 说明 |
|------|------|
| `-c, --config PATH` | 配置文件路径（默认：llms-build-go.yml） |
| `-d, --docs PATH` | 文档路径 |
| `-o, --output PATH` | 输出文件路径 |
| `-u, --url URL` | 要获取的 URL |
| `-v, --verbose` | 详细输出 |
| `-s, --suffix SUFFIX` | 转换文件的后缀（bulk-transform） |

## 配置文件

在项目中创建 `llms-build-go.yml`：

```yaml
# 用于链接展开的基础 URL
base_url: https://example.com

# 项目标题
title: 我的项目

# 默认输出路径
output: llms.txt

# 内容移除选项
remove_comments: true
remove_badges: true
remove_frontmatter: true
remove_images: true
remove_code_examples: false

# 内容增强
convert_urls: true
normalize_whitespace: true
normalize_headings: true
heading_separator: " / "

# 元数据
include_metadata: true
include_priority: true
include_tokens: true
```

## llms.txt 格式

```markdown
# 项目标题

> 项目描述

## Documentation
- [链接标题](https://example.com/path): 描述 (priority:high, tokens:123)

## Examples
- [示例](https://example.com/example): 描述

## Optional
- [其他](https://example.com/other): 描述
```

## 架构

```
┌─────────────────────────────────────────────────────────────┐
│                         CLI                                 │
│                    (cobra 命令)                              │
└─────────────────────────────────────────────────────────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        ▼                     ▼                     ▼
┌───────────────┐    ┌───────────────┐    ┌───────────────┐
│    Fetcher    │    │   Converter   │    │  Transformer  │
│  (HTTP 获取)   │───▶│ (HTML→Markdown)│───▶│ (清理/链接)   │
└───────────────┘    └───────────────┘    └───────────────┘
                                                    │
                                                    ▼
                    ┌───────────────┐    ┌───────────────┐
                    │   Generator   │◀───│    Parser     │
                    │ (llms.txt)   │    │               │
                    └───────────────┘    └───────────────┘
                                │
                                ▼
                    ┌───────────────┐
                    │   Validator   │
                    └───────────────┘
```

## 模块

| 模块 | 路径 | 说明 |
|------|------|------|
| fetcher | `internal/fetcher/` | URL 获取，支持重定向 |
| converter | `internal/converter/` | HTML 转 Markdown |
| transformer | `internal/transformer/` | Markdown 转换管道 |
| generator | `internal/generator/` | llms.txt 生成器 |
| validator | `internal/validator/` | 格式验证 |
| config | `internal/config/` | YAML 配置加载 |
| url2llms | `internal/url2llms/` | URL 转 llms.txt |

## 测试

```bash
# 运行所有测试
go test ./... -v

# 带覆盖率
go test ./... -cover
```

## 许可证

MIT License
