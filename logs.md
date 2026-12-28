# 操作日志（UTC）

## 2026-12-28T14:12:06Z 初始化与需求分析

- 查看当前目录文件：`AGENTS.md`、`SwitchyOptions.bak`、`ZeroOmegaOptions-2026-12-28T14_01_43.800Z.bak`。
- 分析 SwitchySharp 备份格式：Base64 编码，解码后为 JSON；`profiles/config/rules/selectedProfile/defaultRule/quickSwitchProfiles` 六个字段为双层 JSON 字符串。
- 分析 ZeroOmega 备份格式：明文 JSON，`schemaVersion=2`，顶层使用 `+` 前缀表示情景模式、`-` 前缀表示全局设置。
- 确认实现方案：Go 单文件 CLI（`-in/-out`），TDD 开发，全量覆盖规则/代理场景；`*.bak` 不入库。

## 2026-12-28T14:12:30Z 项目初始化

- 执行 `git init` 初始化仓库。
- 新增 `.gitignore`：忽略 `*.bak`、Go 编译产物、本项目产物（`switchy2omega`）。
- 复制系统 `GPL-3` 许可证为 `LICENSE`。
- 新增 `README.md`、`go.mod`，创建 `cmd/switchy2omega` 与 `internal/convert` 目录。

## 2026-12-28T14:13:10Z TDD：先写测试

- 新增 `internal/convert/convert_test.go`：覆盖 Base64+双层JSON 解析、HTTP/SOCKS4/SOCKS5/分协议代理、bypassList、wildcard/regexp 的 Host/URL 条件映射、defaultRule 兜底、启动项映射、ruleList 启用、真实样本转换。
- 新增 `cmd/switchy2omega/main_test.go`：覆盖 CLI 单文件转换与缺参校验。
- 先运行测试，确认因未实现而失败（编译错误）。

## 2026-12-28T14:14:20Z 实现与验证

- 实现 `internal/convert/switchy.go`：解析 SwitchySharp 备份（Base64 + 双层 JSON，规则按原始顺序解析）。
- 实现 `internal/convert/convert.go`：转换为 ZeroOmega 结构（FixedProfile/SwitchProfile/RuleListProfile、条件映射、设置映射）。
- 实现 `cmd/switchy2omega/main.go`：`-in/-out` 单文件转换 CLI。
- 执行 `go test ./...` 全部通过。
- 使用真实样本验证：`go run ./cmd/switchy2omega -in SwitchyOptions.bak -out /tmp/opencode/omega-converted.bak`，输出包含 4 个情景（3 个手动 + 1 个 auto switch）、71 条规则、`schemaVersion=2`、`defaultProfileName=pi`。

## 2026-12-28T14:30:00Z 多平台兼容性检查与补充

- 按 README 多平台编译设定检查代码：仅使用 Go 标准库，无 CGO/unsafe/syscall/平台特定 build tags。
- 实测交叉编译通过：linux/amd64、linux/arm64、darwin/amd64、windows/amd64（`CGO_ENABLED=0`）。
- 补充 darwin/arm64（Apple Silicon）编译目标到 README，并实测编译通过。

## 2026-12-28T14:45:00Z 隐私清理：替换测试中的真实内网 IP

- 将测试代码中的真实内网 IP `198.51.100.10` 替换为文档示例 IP `198.51.100.10`（RFC 5737）。
- 将测试代码中的内网示例 IP `203.0.113.1` 替换为文档示例 IP `203.0.113.1`（RFC 5737）。
- 重写 git 全部历史版本，确保历史中不残留上述内网 IP。

## 2026-12-28T15:38:15Z 润色 AGENTS.md 安全检查条目

- 润色 `AGENTS.md` 第 7 行“安全检查”措辞：统一标点与表述，去除重复，明确“本机用户名”与“提交信息”范围。
- 保持原有语义不变，补充例外说明格式为“（Git author/committer 除外）”。

## 2026-12-28T15:42:41Z 修复 https 全站 URL 通配触发 Chrome 52 限制告警

- 问题：转换后的 ZeroOmega 备份在 Switch rules 界面提示 “Full URL matching is no longer possible for https:// URLs as of Chrome 52...”，原因是全站 URL 通配（如 `*.cn/*`、`*://*.example.com/*`）被转换为 `UrlWildcardCondition`。
- TDD：先修改/新增测试（`internal/convert/convert_test.go`），覆盖全站通配降级为 Host 通配、pattern 归一化、带具体路径的 URL 通配保守保留、真实样本不再产出 URL 条件；先运行测试确认失败。
- 实现：在 `internal/convert/convert.go` 中将 `mapConditionType` 重构为 `mapCondition`，新增 `wildcardHostPattern`，对路径仅为 `/*`（或等价全站） 的 wildcard 降级为 `HostWildcardCondition` 并去除 scheme/路径；带具体路径的规则保持 `UrlWildcardCondition`。
- 验证：`go test ./...` 全部通过；真实样本转换后 71 条规则均不再产生 URL 条件。
- 文档：更新 `README.md` 功能说明与变动记录。
