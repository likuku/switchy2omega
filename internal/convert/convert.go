package convert

import (
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
)

// Convert 将 SwitchySharp 备份转换为 ZeroOmega 备份（map 形式，便于 JSON 输出）。
func Convert(bak *SwitchyBackup) map[string]any {
	out := map[string]any{}

	// 先建立 id -> 显示名 的映射，供规则引用。
	idToName := map[string]string{
		"direct": "direct",
	}
	// 收集并排序 profile，保证输出稳定
	profileIDs := make([]string, 0, len(bak.Profiles))
	for id := range bak.Profiles {
		profileIDs = append(profileIDs, id)
	}
	sort.Strings(profileIDs)

	for _, id := range profileIDs {
		p := bak.Profiles[id]
		name := p.Name
		if strings.TrimSpace(name) == "" {
			name = p.ID
		}
		if strings.TrimSpace(name) == "" {
			name = id
		}
		idToName[id] = name
		if p.ID != "" {
			idToName[p.ID] = name
		}
	}

	// 转换手动代理 profile
	for _, id := range profileIDs {
		p := bak.Profiles[id]
		if isAutoProfile(p) {
			continue
		}
		if p.ProxyMode == "direct" {
			// direct 是内置情景，不需要导出
			continue
		}
		if p.ProxyMode != "manual" && p.ProxyMode != "" {
			// 未知模式时，尽量按 manual 处理（有代理信息就转）
			if !hasAnyProxy(p) {
				continue
			}
		}
		name := idToName[id]
		key := "+" + name
		out[key] = convertFixedProfile(p, name)
	}

	// 转换自动切换 profile
	autoName := "auto switch"
	if bak.SelectedProfile.ProxyMode == "auto" && bak.SelectedProfile.Name != "" {
		// 保留习惯命名 "auto switch"
		autoName = "auto switch"
	}
	_ = autoName

	hasAuto := bak.Config.ProxyMode == "auto" || bak.SelectedProfile.ProxyMode == "auto" || len(bak.Rules) > 0 || bak.Config.SwitchRules || bak.Config.RuleListEnabled
	if hasAuto {
		rules := make([]any, 0, len(bak.Rules))
		for _, r := range bak.Rules {
			rules = append(rules, convertRule(r, idToName))
		}
		defaultProfileName := resolveProfileRef(bak.DefaultRule.ProfileID, idToName)
		if defaultProfileName == "" {
			defaultProfileName = "direct"
		}

		out["+auto switch"] = map[string]any{
			"color":              "#99dd99",
			"defaultProfileName": defaultProfileName,
			"name":               "auto switch",
			"profileType":        "SwitchProfile",
			"revision":           "1",
			"rules":              rules,
		}

		// 如果启用了规则列表，生成 RuleListProfile
		if bak.Config.RuleListEnabled {
			match := resolveProfileRef(bak.Config.RuleListProfileID, idToName)
			if match == "" {
				match = "direct"
			}
			out["+__ruleListOf_auto switch"] = map[string]any{
				"color":              "#99dd99",
				"defaultProfileName": "direct",
				"format":             "AutoProxy",
				"matchProfileName":   match,
				"name":               "__ruleListOf_auto switch",
				"profileType":        "RuleListProfile",
				"revision":           "1",
				"ruleList":           "",
				"sourceUrl":          bak.Config.RuleListURL,
			}
			// 当 rule list 启用时，让 auto switch 兜底走 rule list（与 ZeroOmega 常见结构一致）
			// 但保留 defaultRule 语义：rule list 的 defaultProfileName 用 defaultRule
			rl := out["+__ruleListOf_auto switch"].(map[string]any)
			rl["defaultProfileName"] = defaultProfileName
			sw := out["+auto switch"].(map[string]any)
			sw["defaultProfileName"] = "__ruleListOf_auto switch"
		}
	}

	// 全局设置
	out["schemaVersion"] = 2
	out["-enableQuickSwitch"] = bak.Config.QuickSwitch
	out["-confirmDeletion"] = boolOrDefault(bak.Config.ConfirmDeletion, true)
	out["-refreshOnProfileChange"] = bak.Config.RefreshTab
	out["-revertProxyChanges"] = bak.Config.PreventProxyChanges
	out["-monitorWebRequests"] = bak.Config.MonitorProxyChanges
	out["-downloadInterval"] = parseIntDefault(bak.Config.RuleListReload, 1440)
	out["-showExternalProfile"] = true
	out["-showInspectMenu"] = true
	out["-addConditionsToBottom"] = false

	// startup profile
	startup := resolveStartupProfile(bak.Config.StartupProfileID, bak.SelectedProfile)
	out["-startupProfileName"] = startup

	// quick switch profiles
	if len(bak.QuickSwitch) > 0 {
		out["-quickSwitchProfiles"] = bak.QuickSwitch
	} else {
		out["-quickSwitchProfiles"] = []any{}
	}

	return out
}

// ConvertBytes 解析 SwitchySharp 备份并输出 ZeroOmega JSON。
func ConvertBytes(data []byte) ([]byte, error) {
	bak, err := ParseSwitchy(data)
	if err != nil {
		return nil, err
	}
	out := Convert(bak)
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("序列化输出失败: %w", err)
	}
	b = append(b, '\n')
	return b, nil
}

func convertFixedProfile(p SwitchyProfile, name string) map[string]any {
	out := map[string]any{
		"name":        name,
		"profileType": "FixedProfile",
		"color":       normalizeColor(p.Color),
		"revision":    "1",
	}

	bypass := parseBypassList(p.ProxyExceptions)
	out["bypassList"] = bypass

	if p.UseSameProxy && strings.TrimSpace(p.ProxyHTTP) != "" {
		out["fallbackProxy"] = parseProxyServer(p.ProxyHTTP, "http")
	} else {
		// 分协议
		if strings.TrimSpace(p.ProxyHTTP) != "" {
			out["proxyForHttp"] = parseProxyServer(p.ProxyHTTP, "http")
		}
		if strings.TrimSpace(p.ProxyHTTPS) != "" {
			out["proxyForHttps"] = parseProxyServer(p.ProxyHTTPS, "http")
		}
		if strings.TrimSpace(p.ProxyFtp) != "" {
			out["proxyForFtp"] = parseProxyServer(p.ProxyFtp, "http")
		}
		if strings.TrimSpace(p.ProxySocks) != "" {
			scheme := "socks5"
			if p.SocksVersion == 4 {
				scheme = "socks4"
			}
			out["fallbackProxy"] = parseProxyServer(p.ProxySocks, scheme)
		}
		// 如果只配了 http 且没配其它，也放到 fallbackProxy 方便
		if out["fallbackProxy"] == nil && out["proxyForHttp"] != nil && out["proxyForHttps"] == nil && out["proxyForFtp"] == nil {
			out["fallbackProxy"] = out["proxyForHttp"]
			delete(out, "proxyForHttp")
		}
	}

	// SOCKS 代理时默认开启远程 DNS（与 ZeroOmega 常见行为一致）
	if fp, ok := out["fallbackProxy"].(map[string]any); ok {
		scheme, _ := fp["scheme"].(string)
		if strings.HasPrefix(scheme, "socks") {
			out["proxyDNS"] = true
		}
	}

	return out
}

func convertRule(r SwitchyRule, idToName map[string]string) map[string]any {
	condType, pattern := mapCondition(r.PatternType, r.URLPattern)
	profileName := resolveProfileRef(r.ProfileID, idToName)
	if profileName == "" {
		profileName = "direct"
	}
	return map[string]any{
		"condition": map[string]any{
			"conditionType": condType,
			"pattern":       pattern,
		},
		"profileName": profileName,
	}
}

// mapCondition 将 SwitchySharp 的规则映射为 ZeroOmega 条件类型和 pattern。
// 对于“全站 URL 通配”（路径仅为 /*）会降级为 Host 通配，并归一化 pattern，
// 以避免 Chrome 52+ 无法对 https 请求做完整 URL 匹配导致的告警。
func mapCondition(patternType, pattern string) (string, string) {
	pt := strings.ToLower(strings.TrimSpace(patternType))
	isRegex := pt == "regexp" || pt == "regex"
	p := strings.TrimSpace(pattern)

	if isRegex {
		if isURLPattern(p) {
			return "UrlRegexCondition", p
		}
		return "HostRegexCondition", p
	}

	// wildcard：优先尝试把“全站 URL 通配”降级为 Host 通配
	if host, ok := wildcardHostPattern(p); ok {
		return "HostWildcardCondition", host
	}
	if isURLPattern(p) {
		return "UrlWildcardCondition", p
	}
	return "HostWildcardCondition", p
}

func isURLPattern(pattern string) bool {
	p := strings.TrimSpace(pattern)
	if p == "" {
		return false
	}
	// 含 scheme 或路径分隔符时，按 URL 模式处理
	if strings.Contains(p, "://") {
		return true
	}
	// 像 *.example.com/* 或 example.com/path 这种也算 URL wildcard
	// 但注意 *.cn 这种纯 host 通配不应算 URL
	if strings.Contains(p, "/") {
		return true
	}
	return false
}

// wildcardHostPattern 判断 wildcard pattern 是否为“全站匹配”（路径仅为 /* 或空）。
// 若是，返回归一化后的 host pattern；否则返回 ("", false)。
func wildcardHostPattern(pattern string) (string, bool) {
	p := strings.TrimSpace(pattern)
	if p == "" {
		return "", false
	}

	hostPart := p
	if strings.Contains(p, "://") {
		parts := strings.SplitN(p, "://", 2)
		hostPart = parts[1]
	} else if !strings.Contains(p, "/") {
		// 不含 scheme 也不含路径，本来就是 host 通配
		return "", false
	}

	// 此时 hostPart 可能是 "www.example.com/*"、"*.cn/*"、"example.com/path"
	slash := strings.Index(hostPart, "/")
	if slash < 0 {
		// 有 scheme 但没有路径，如 "*://www.example.com" 视为全站
		host := strings.TrimSpace(hostPart)
		if host == "" {
			return "", false
		}
		return host, true
	}

	host := hostPart[:slash]
	path := hostPart[slash:] // 包含 '/'
	// 仅当路径是 "/*" 或 "/" 或 "*" 时，才认为是全站匹配，可安全降级
	if path == "/*" || path == "/" || path == "*" {
		host = strings.TrimSpace(host)
		if host == "" {
			return "", false
		}
		return host, true
	}

	return "", false
}

func parseProxyServer(raw, defaultScheme string) map[string]any {
	s := strings.TrimSpace(raw)
	scheme := defaultScheme
	// 支持 scheme://host:port
	if strings.Contains(s, "://") {
		parts := strings.SplitN(s, "://", 2)
		scheme = strings.ToLower(parts[0])
		s = parts[1]
	}

	host := s
	port := 0
	if h, p, err := net.SplitHostPort(s); err == nil {
		host = h
		port, _ = strconv.Atoi(p)
	} else {
		// 可能是 host:port 但 host 没有括号等，或者只有 host
		// 尝试简单按最后一个冒号切
		if idx := strings.LastIndex(s, ":"); idx > 0 && idx < len(s)-1 {
			maybePort := s[idx+1:]
			if n, err := strconv.Atoi(maybePort); err == nil {
				host = s[:idx]
				port = n
			}
		}
	}

	if port == 0 {
		port = defaultPortForScheme(scheme)
	}

	return map[string]any{
		"scheme": scheme,
		"host":   host,
		"port":   port,
	}
}

func defaultPortForScheme(scheme string) int {
	switch strings.ToLower(scheme) {
	case "http":
		return 8080
	case "https":
		return 443
	case "socks4", "socks5":
		return 1080
	default:
		return 8080
	}
}

func parseBypassList(exceptions string) []any {
	s := strings.TrimSpace(exceptions)
	if s == "" {
		return []any{}
	}
	// SwitchySharp 用分号分隔，也可能有逗号/换行
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ';' || r == ',' || r == '\n' || r == '\r'
	})
	out := make([]any, 0, len(parts))
	seen := map[string]bool{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, map[string]any{
			"conditionType": "BypassCondition",
			"pattern":       p,
		})
	}
	return out
}

func resolveProfileRef(ref string, idToName map[string]string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	if ref == "direct" {
		return "direct"
	}
	if name, ok := idToName[ref]; ok {
		return name
	}
	// 可能 ref 本身就是名字
	return ref
}

func resolveStartupProfile(startupID string, selected SwitchyProfile) string {
	id := strings.TrimSpace(startupID)
	if id == "" {
		id = selected.ID
	}
	switch id {
	case "auto", "":
		// 如果有 auto 相关配置，默认 auto switch
		if selected.ProxyMode == "auto" || id == "auto" {
			return "auto switch"
		}
		return "direct"
	case "direct":
		return "direct"
	default:
		// 返回 profile 名（通常 id==name）
		return id
	}
}

func isAutoProfile(p SwitchyProfile) bool {
	return p.ProxyMode == "auto" || p.ID == "auto"
}

func hasAnyProxy(p SwitchyProfile) bool {
	return strings.TrimSpace(p.ProxyHTTP) != "" ||
		strings.TrimSpace(p.ProxyHTTPS) != "" ||
		strings.TrimSpace(p.ProxyFtp) != "" ||
		strings.TrimSpace(p.ProxySocks) != ""
}

func normalizeColor(c string) string {
	c = strings.TrimSpace(c)
	if c == "" {
		return "#99ccee"
	}
	// SwitchySharp 用名字如 red/blue/yellow/auto-blue，ZeroOmega 用 #hex 或名字都可
	colors := map[string]string{
		"red":       "#e74c3c",
		"blue":      "#99ccee",
		"yellow":    "#f1c40f",
		"green":     "#99dd99",
		"auto-blue": "#99dd99",
		"black":     "#333333",
	}
	if v, ok := colors[strings.ToLower(c)]; ok {
		return v
	}
	if strings.HasPrefix(c, "#") {
		return c
	}
	return "#99ccee"
}

func boolOrDefault(v bool, def bool) bool {
	// bool 零值是 false，无法区分“没设置”和“设为 false”
	// 这里调用方传入具体值即可；def 仅作语义提示不强制使用
	return v
}

func parseIntDefault(s string, def int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
