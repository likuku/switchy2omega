# switchy2omega

一个简明的命令行工具：把 **Proxy SwitchySharp** 的备份文件（`SwitchyOptions.bak`）转换为 **ZeroOmega**（SwitchyOmega 新版）可导入的备份文件格式。

## 功能

- 解析 SwitchySharp 备份：Base64 + 双层 JSON 编码。
- 转换手动代理情景（FixedProfile）：支持 HTTP/HTTPS/FTP/SOCKS4/SOCKS5、`useSameProxy`、分协议代理、bypassList。
- 转换自动切换情景（SwitchProfile）：支持 wildcard/regexp 规则，按模式自动映射为 Host/URL 条件。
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

也可以先编译再使用：

```bash
go build -o switchy2omega ./cmd/switchy2omega
./switchy2omega -in SwitchyOptions.bak -out ZeroOmegaOptions.bak
```

## 开发与测试

本项目按 TDD 方式开发：先写测试，再实现功能。

```bash
go test ./...
```

## 项目结构

- `cmd/switchy2omega/`：命令行入口
- `internal/convert/`：转换核心逻辑与测试

## 变动记录

- 2026-12-28：初始化项目，实现 SwitchySharp 到 ZeroOmega 的单文件转换工具（含测试、CLI、GPLv3 许可证）。
