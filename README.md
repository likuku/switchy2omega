# switchy2omega

一个简明的命令行工具：把 **Proxy SwitchySharp** 的备份文件（`SwitchyOptions.bak`）转换为 **ZeroOmega**（SwitchyOmega 新版）可导入的备份文件格式。

## 功能

- 解析 SwitchySharp 备份：Base64 + 双层 JSON 编码。
- 转换手动代理情景（FixedProfile）：支持 HTTP/HTTPS/FTP/SOCKS4/SOCKS5、`useSameProxy`、分协议代理、bypassList。
- 转换自动切换情景（SwitchProfile）：支持 wildcard/regexp 规则，按模式自动映射为 Host/URL 条件。
- 全站 URL 通配（如 `*.cn/*`、`*://*.example.com/*`）会自动降级为 Host 通配（如 `*.cn`、`*.example.com`），避免 Chrome 52+ 对 https 完整 URL 匹配的限制告警。
- 带具体路径的 URL 通配会保守保留为 URL 条件（避免放宽匹配语义）。
- 转换默认规则（defaultRule）作为自动切换的兜底情景。
- 支持规则列表（ruleList）情景（当启用时）。
- 转换常用全局设置（启动情景、快速切换、确认删除等）。

## 环境要求

- Go 1.25+（开发环境：go1.27.5 linux/amd64）

## 使用方法

单文件转换（`-in` 输入 SwitchySharp 备份，`-out` 输出 ZeroOmega 备份）：

```bash
go run ./cmd/switchy2omega -in SwitchyOptions.bak -out ZeroOmegaOptions.bak
```

也可以先编译再使用二进制：

```bash
go build -o switchy2omega ./cmd/switchy2omega
./switchy2omega -in SwitchyOptions.bak -out ZeroOmegaOptions.bak
```

## 编译与交叉编译指南

本项目使用 Go module，模块名为 `switchy2omega`。在项目根目录下使用 `go build` 进行跨平台编译，推荐在无 CGO 环境下进行静态编译。

**构建当前平台二进制**：

```bash
go build -o switchy2omega ./cmd/switchy2omega
```

**跨平台静态编译**：

```bash
# Linux x86_64-bit Intel
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o switchy2omega-linux-amd64 ./cmd/switchy2omega

# Linux ARM 64-bit
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o switchy2omega-linux-arm64 ./cmd/switchy2omega

# macOS x86_64-bit (Intel)
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o switchy2omega-darwin-amd64 ./cmd/switchy2omega

# macOS ARM 64-bit (Apple Silicon)
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o switchy2omega-darwin-arm64 ./cmd/switchy2omega

# Windows x86_64-bit
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o switchy2omega-windows-amd64.exe ./cmd/switchy2omega
```

编译产物将自动被 `.gitignore` 忽略，不需要手动管理。

## 开发与测试

本项目按 TDD 方式开发：先写测试，再实现功能。

```bash
go test ./...
```

全部测试通过后方可提交代码。

## 项目结构

- `cmd/switchy2omega/`：命令行入口
- `internal/convert/`：转换核心逻辑与测试

## 变动记录

- 2026-12-28：初始化项目，实现 SwitchySharp 到 ZeroOmega 的单文件转换工具（含测试、CLI、GPLv3 许可证）。
- 2026-12-28：修复全站 URL 通配规则在 ZeroOmega 中触发 “Full URL matching is no longer possible for https:// URLs as of Chrome 52” 告警的问题；将 `/*` 全站通配降级为 Host 通配并归一化 pattern。
