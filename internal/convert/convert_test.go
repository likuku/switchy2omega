package convert

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestParseSwitchy_解码Base64和双层JSON(t *testing.T) {
	input := makeSwitchyBackup(t, map[string]any{
		"profiles": map[string]any{},
		"config":   map[string]any{},
		"rules":    map[string]any{},
		"selectedProfile": map[string]any{
			"name": "[Auto Switch]", "proxyMode": "auto", "id": "auto",
		},
		"defaultRule":         map[string]any{"id": "defaultRule", "name": "Default Rule", "urlPattern": "", "patternType": "wildcard", "profileId": "direct"},
		"quickSwitchProfiles": []any{},
	})

	bak, err := ParseSwitchy(input)
	if err != nil {
		t.Fatalf("ParseSwitchy 返回错误: %v", err)
	}
	if bak.DefaultRule.ProfileID != "direct" {
		t.Fatalf("DefaultRule.ProfileID = %q, 期望 direct", bak.DefaultRule.ProfileID)
	}
	if bak.SelectedProfile.ID != "auto" {
		t.Fatalf("SelectedProfile.ID = %q, 期望 auto", bak.SelectedProfile.ID)
	}
}

func TestParseSwitchy_非法输入(t *testing.T) {
	_, err := ParseSwitchy([]byte("not-base64!!!"))
	if err == nil {
		t.Fatalf("期望返回错误，但得到 nil")
	}
}

func TestConvert_手动HTTP代理_UseSameProxy(t *testing.T) {
	bak := &SwitchyBackup{
		Profiles: map[string]SwitchyProfile{
			"freebsd-http": {
				Name: "freebsd-http", ProxyMode: "manual", ProxyHTTP: "198.51.100.10:8118",
				UseSameProxy: true, SocksVersion: 4, Color: "red", ID: "freebsd-http",
				ProxyExceptions: "localhost; 127.0.0.1; <local>",
			},
		},
		Config:          SwitchyConfig{StartupProfileID: "freebsd-http"},
		Rules:           []SwitchyRule{},
		SelectedProfile: SwitchyProfile{ID: "freebsd-http"},
		DefaultRule:     SwitchyRule{ID: "defaultRule", ProfileID: "direct"},
	}
	out := Convert(bak)

	p := mustProfile(t, out, "+freebsd-http")
	if p["profileType"] != "FixedProfile" {
		t.Fatalf("profileType=%v", p["profileType"])
	}
	fp := mustMap(t, p["fallbackProxy"])
	if fp["scheme"] != "http" || fp["host"] != "198.51.100.10" || portNum(fp["port"]) != 8118 {
		t.Fatalf("fallbackProxy=%v", fp)
	}
	bypass := mustSlice(t, p["bypassList"])
	if len(bypass) != 3 {
		t.Fatalf("bypassList 长度=%d, 内容=%v", len(bypass), bypass)
	}
	if mustMap(t, bypass[2])["pattern"] != "<local>" {
		t.Fatalf("第三个 bypass=%v", bypass[2])
	}
}

func TestConvert_SOCKS5代理(t *testing.T) {
	bak := &SwitchyBackup{
		Profiles: map[string]SwitchyProfile{
			"lo": {Name: "lo", ProxyMode: "manual", ProxySocks: "127.0.0.1:1086", SocksVersion: 5, ID: "lo"},
		},
		Config:          SwitchyConfig{},
		Rules:           []SwitchyRule{},
		SelectedProfile: SwitchyProfile{ID: "lo"},
		DefaultRule:     SwitchyRule{ID: "defaultRule", ProfileID: "direct"},
	}
	out := Convert(bak)
	fp := mustMap(t, mustProfile(t, out, "+lo")["fallbackProxy"])
	if fp["scheme"] != "socks5" || fp["host"] != "127.0.0.1" || portNum(fp["port"]) != 1086 {
		t.Fatalf("fallbackProxy=%v", fp)
	}
}

func TestConvert_SOCKS4代理(t *testing.T) {
	bak := &SwitchyBackup{
		Profiles: map[string]SwitchyProfile{
			"s4": {Name: "s4", ProxyMode: "manual", ProxySocks: "203.0.113.1:1080", SocksVersion: 4, ID: "s4"},
		},
		Config:      SwitchyConfig{},
		Rules:       []SwitchyRule{},
		DefaultRule: SwitchyRule{ID: "defaultRule", ProfileID: "direct"},
	}
	out := Convert(bak)
	fp := mustMap(t, mustProfile(t, out, "+s4")["fallbackProxy"])
	if fp["scheme"] != "socks4" {
		t.Fatalf("scheme=%v", fp["scheme"])
	}
}

func TestConvert_分协议代理(t *testing.T) {
	bak := &SwitchyBackup{
		Profiles: map[string]SwitchyProfile{
			"mix": {
				Name: "mix", ProxyMode: "manual", ID: "mix",
				ProxyHTTP: "1.1.1.1:8080", ProxyHTTPS: "2.2.2.2:8443", ProxyFtp: "3.3.3.3:2121",
				UseSameProxy: false,
			},
		},
		Config:      SwitchyConfig{},
		Rules:       []SwitchyRule{},
		DefaultRule: SwitchyRule{ID: "defaultRule", ProfileID: "direct"},
	}
	out := Convert(bak)
	p := mustProfile(t, out, "+mix")
	httpP := mustMap(t, p["proxyForHttp"])
	httpsP := mustMap(t, p["proxyForHttps"])
	ftpP := mustMap(t, p["proxyForFtp"])
	if httpP["host"] != "1.1.1.1" || portNum(httpP["port"]) != 8080 || httpP["scheme"] != "http" {
		t.Fatalf("proxyForHttp=%v", httpP)
	}
	if httpsP["host"] != "2.2.2.2" || portNum(httpsP["port"]) != 8443 || httpsP["scheme"] != "http" {
		t.Fatalf("proxyForHttps=%v", httpsP)
	}
	if ftpP["host"] != "3.3.3.3" || portNum(ftpP["port"]) != 2121 || ftpP["scheme"] != "http" {
		t.Fatalf("proxyForFtp=%v", ftpP)
	}
}

func TestConvert_AutoSwitch规则映射(t *testing.T) {
	bak := &SwitchyBackup{
		Profiles: map[string]SwitchyProfile{
			"pi": {Name: "pi", ProxyMode: "manual", ProxySocks: "198.51.100.10:1080", SocksVersion: 5, ID: "pi"},
		},
		Config: SwitchyConfig{StartupProfileID: "auto", ProxyMode: "auto"},
		Rules: []SwitchyRule{
			{ID: "r1", Name: "cn", URLPattern: "*.cn/*", PatternType: "wildcard", ProfileID: "direct"},
			{ID: "r2", Name: "cctv", URLPattern: "*://*.cctv.com/*", PatternType: "wildcard", ProfileID: "direct"},
			{ID: "r3", Name: "hostonly", URLPattern: "*.example.com", PatternType: "wildcard", ProfileID: "pi"},
			{ID: "r4", Name: "regexp-url", URLPattern: "^https://.*\\.google\\.com/.*", PatternType: "regexp", ProfileID: "pi"},
			{ID: "r5", Name: "regexp-host", URLPattern: ".*\\.google\\.com", PatternType: "regexp", ProfileID: "pi"},
		},
		SelectedProfile: SwitchyProfile{ID: "auto", ProxyMode: "auto", Name: "[Auto Switch]"},
		DefaultRule:     SwitchyRule{ID: "defaultRule", Name: "Default Rule", PatternType: "wildcard", ProfileID: "pi"},
	}
	out := Convert(bak)
	sw := mustProfile(t, out, "+auto switch")
	if sw["profileType"] != "SwitchProfile" {
		t.Fatalf("profileType=%v", sw["profileType"])
	}
	// 默认兜底应指向 pi
	if sw["defaultProfileName"] != "pi" {
		t.Fatalf("defaultProfileName=%v", sw["defaultProfileName"])
	}
	rules := mustSlice(t, sw["rules"])
	if len(rules) != 5 {
		t.Fatalf("rules 长度=%d", len(rules))
	}
	// 找到各规则检查 conditionType
	byName := map[string]map[string]any{}
	for _, r := range rules {
		rm := mustMap(t, r)
		cond := mustMap(t, rm["condition"])
		byName[cond["pattern"].(string)] = rm
	}
	// 全站 URL 通配（仅 /* 路径）应降级为 Host 条件，避免 Chrome 52+ https 完整 URL 限制
	assertCondType(t, byName, "*.cn", "HostWildcardCondition")
	assertCondType(t, byName, "*.cctv.com", "HostWildcardCondition")
	assertCondType(t, byName, "*.example.com", "HostWildcardCondition")
	assertCondType(t, byName, "^https://.*\\.google\\.com/.*", "UrlRegexCondition")
	assertCondType(t, byName, ".*\\.google\\.com", "HostRegexCondition")

	// profileName 映射
	if mustMap(t, byName["*.example.com"]["condition"])["pattern"] == nil {
		t.Fatal("impossible")
	}
	if byName["*.example.com"]["profileName"] != "pi" {
		t.Fatalf("profileName=%v", byName["*.example.com"]["profileName"])
	}
	if byName["*.cn"]["profileName"] != "direct" {
		t.Fatalf("direct profileName=%v", byName["*.cn"]["profileName"])
	}
}

func TestConvert_启动情景映射(t *testing.T) {
	bak := &SwitchyBackup{
		Profiles:        map[string]SwitchyProfile{},
		Config:          SwitchyConfig{StartupProfileID: "auto", QuickSwitch: true, ConfirmDeletion: false, PreventProxyChanges: true, MonitorProxyChanges: true},
		Rules:           []SwitchyRule{},
		DefaultRule:     SwitchyRule{ProfileID: "direct"},
		SelectedProfile: SwitchyProfile{ID: "auto"},
	}
	out := Convert(bak)
	if out["-startupProfileName"] != "auto switch" {
		t.Fatalf("-startupProfileName=%v", out["-startupProfileName"])
	}
	if out["-enableQuickSwitch"] != true {
		t.Fatalf("-enableQuickSwitch=%v", out["-enableQuickSwitch"])
	}
	if out["-confirmDeletion"] != false {
		t.Fatalf("-confirmDeletion=%v", out["-confirmDeletion"])
	}
	if out["-revertProxyChanges"] != true {
		t.Fatalf("-revertProxyChanges=%v", out["-revertProxyChanges"])
	}
	if out["schemaVersion"] != 2 {
		t.Fatalf("schemaVersion=%v", out["schemaVersion"])
	}
}

func TestConvert_RuleList启用(t *testing.T) {
	bak := &SwitchyBackup{
		Profiles: map[string]SwitchyProfile{},
		Config: SwitchyConfig{
			RuleListEnabled:   true,
			RuleListURL:       "https://example.com/rules.txt",
			RuleListProfileID: "pi",
			StartupProfileID:  "auto",
		},
		Rules:       []SwitchyRule{},
		DefaultRule: SwitchyRule{ProfileID: "direct"},
	}
	out := Convert(bak)
	rl := mustProfile(t, out, "+__ruleListOf_auto switch")
	if rl["profileType"] != "RuleListProfile" {
		t.Fatalf("profileType=%v", rl["profileType"])
	}
	if rl["sourceUrl"] != "https://example.com/rules.txt" {
		t.Fatalf("sourceUrl=%v", rl["sourceUrl"])
	}
	if rl["matchProfileName"] != "pi" {
		t.Fatalf("matchProfileName=%v", rl["matchProfileName"])
	}
}

func TestConvertBytes_真实样本(t *testing.T) {
	// 从仓库根目录读取样本（测试在 internal/convert 下运行）
	root := filepath.Clean("../..")
	in, err := os.ReadFile(filepath.Join(root, "SwitchyOptions.bak"))
	if err != nil {
		t.Fatalf("读取样本失败: %v", err)
	}
	outBytes, err := ConvertBytes(in)
	if err != nil {
		t.Fatalf("ConvertBytes 失败: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(outBytes, &out); err != nil {
		t.Fatalf("输出不是合法 JSON: %v", err)
	}
	if out["schemaVersion"] != float64(2) {
		t.Fatalf("schemaVersion=%v", out["schemaVersion"])
	}
	// 应包含 3 个手动 profile + 1 个 auto switch
	for _, name := range []string{"+freebsd-http", "+lo", "+pi", "+auto switch"} {
		if _, ok := out[name]; !ok {
			t.Fatalf("缺少 profile: %s", name)
		}
	}
	sw := mustMap(t, out["+auto switch"])
	if sw["defaultProfileName"] != "pi" {
		t.Fatalf("defaultProfileName=%v, 期望 pi（来自 defaultRule）", sw["defaultProfileName"])
	}
	rules := mustSlice(t, sw["rules"])
	if len(rules) != 71 {
		t.Fatalf("规则数量=%d, 期望 71", len(rules))
	}
	// startup
	if out["-startupProfileName"] != "auto switch" {
		t.Fatalf("-startupProfileName=%v", out["-startupProfileName"])
	}
}

// ---- helpers ----

func makeSwitchyBackup(t *testing.T, inner map[string]any) []byte {
	t.Helper()
	outer := map[string]string{}
	for k, v := range inner {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		outer[k] = string(b)
	}
	raw, err := json.Marshal(outer)
	if err != nil {
		t.Fatal(err)
	}
	return []byte(base64.StdEncoding.EncodeToString(raw))
}

func mustProfile(t *testing.T, out map[string]any, name string) map[string]any {
	t.Helper()
	v, ok := out[name]
	if !ok {
		t.Fatalf("缺少 key: %s", name)
	}
	return mustMap(t, v)
}

func mustMap(t *testing.T, v any) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("期望 map[string]any，实际 %T: %v", v, v)
	}
	return m
}

func mustSlice(t *testing.T, v any) []any {
	t.Helper()
	s, ok := v.([]any)
	if !ok {
		t.Fatalf("期望 []any，实际 %T: %v", v, v)
	}
	return s
}

func portNum(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return -1
	}
}

func assertCondType(t *testing.T, byName map[string]map[string]any, pattern, want string) {
	t.Helper()
	rm, ok := byName[pattern]
	if !ok {
		t.Fatalf("找不到 pattern=%s 的规则", pattern)
	}
	cond := mustMap(t, rm["condition"])
	if cond["conditionType"] != want {
		t.Fatalf("pattern=%s conditionType=%v, 期望 %s", pattern, cond["conditionType"], want)
	}
}

func TestConvert_全站URL通配降级为Host通配(t *testing.T) {
	bak := &SwitchyBackup{
		Profiles: map[string]SwitchyProfile{
			"pi": {Name: "pi", ProxyMode: "manual", ProxySocks: "127.0.0.1:1080", SocksVersion: 5, ID: "pi"},
		},
		Config: SwitchyConfig{ProxyMode: "auto"},
		Rules: []SwitchyRule{
			{ID: "r1", URLPattern: "*.cn/*", PatternType: "wildcard", ProfileID: "direct"},
			{ID: "r2", URLPattern: "*://*.cctv.com/*", PatternType: "wildcard", ProfileID: "direct"},
			{ID: "r3", URLPattern: "https://*.safecharge.com/*", PatternType: "wildcard", ProfileID: "direct"},
			{ID: "r4", URLPattern: "*://www.1337xx.to/*", PatternType: "wildcard", ProfileID: "direct"},
			{ID: "r5", URLPattern: "http://galaxy.bjcathay.com/*", PatternType: "wildcard", ProfileID: "direct"},
			{ID: "r6", URLPattern: "https://checkout.steampowered.com/*", PatternType: "wildcard", ProfileID: "direct"},
		},
		DefaultRule: SwitchyRule{ID: "defaultRule", ProfileID: "pi"},
	}
	out := Convert(bak)
	rules := mustSlice(t, mustProfile(t, out, "+auto switch")["rules"])
	byPattern := map[string]map[string]any{}
	for _, r := range rules {
		rm := mustMap(t, r)
		cond := mustMap(t, rm["condition"])
		byPattern[cond["pattern"].(string)] = rm
	}

	// 全站匹配（路径仅为 /*）应降级为 HostWildcardCondition，并归一化 pattern
	assertCondType(t, byPattern, "*.cn", "HostWildcardCondition")
	assertCondType(t, byPattern, "*.cctv.com", "HostWildcardCondition")
	assertCondType(t, byPattern, "*.safecharge.com", "HostWildcardCondition")
	assertCondType(t, byPattern, "www.1337xx.to", "HostWildcardCondition")
	assertCondType(t, byPattern, "galaxy.bjcathay.com", "HostWildcardCondition")
	assertCondType(t, byPattern, "checkout.steampowered.com", "HostWildcardCondition")

	// 不应残留原始 URL 形式
	for _, old := range []string{"*.cn/*", "*://*.cctv.com/*", "https://*.safecharge.com/*", "*://www.1337xx.to/*"} {
		if _, ok := byPattern[old]; ok {
			t.Fatalf("不应保留未归一化的 URL pattern: %s", old)
		}
	}
}

func TestConvert_带具体路径的URL通配保守保留(t *testing.T) {
	bak := &SwitchyBackup{
		Profiles: map[string]SwitchyProfile{
			"pi": {Name: "pi", ProxyMode: "manual", ProxySocks: "127.0.0.1:1080", SocksVersion: 5, ID: "pi"},
		},
		Config: SwitchyConfig{ProxyMode: "auto"},
		Rules: []SwitchyRule{
			// 路径不是 /*，降级为 host 会放宽语义，需保留 URL 条件
			{ID: "r1", URLPattern: "https://example.com/api/*", PatternType: "wildcard", ProfileID: "direct"},
			{ID: "r2", URLPattern: "*://example.com/path", PatternType: "wildcard", ProfileID: "direct"},
		},
		DefaultRule: SwitchyRule{ID: "defaultRule", ProfileID: "pi"},
	}
	out := Convert(bak)
	rules := mustSlice(t, mustProfile(t, out, "+auto switch")["rules"])
	byPattern := map[string]map[string]any{}
	for _, r := range rules {
		rm := mustMap(t, r)
		cond := mustMap(t, rm["condition"])
		byPattern[cond["pattern"].(string)] = rm
	}
	assertCondType(t, byPattern, "https://example.com/api/*", "UrlWildcardCondition")
	assertCondType(t, byPattern, "*://example.com/path", "UrlWildcardCondition")
}

func TestConvertBytes_真实样本_全站URL通配已降级(t *testing.T) {
	root := filepath.Clean("../..")
	in, err := os.ReadFile(filepath.Join(root, "SwitchyOptions.bak"))
	if err != nil {
		t.Fatalf("读取样本失败: %v", err)
	}
	outBytes, err := ConvertBytes(in)
	if err != nil {
		t.Fatalf("ConvertBytes 失败: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(outBytes, &out); err != nil {
		t.Fatalf("输出不是合法 JSON: %v", err)
	}
	sw := mustMap(t, out["+auto switch"])
	rules := mustSlice(t, sw["rules"])
	for _, r := range rules {
		rm := mustMap(t, r)
		cond := mustMap(t, rm["condition"])
		ct, _ := cond["conditionType"].(string)
		pattern, _ := cond["pattern"].(string)
		// 真实样本里没有需要按路径区分的规则；全站 URL 通配都应降级，避免 Chrome 52+ https 限制告警
		if ct == "UrlWildcardCondition" || ct == "UrlRegexCondition" {
			t.Fatalf("真实样本不应产生 URL 条件（会触发 Chrome https 限制告警）: type=%s pattern=%s", ct, pattern)
		}
	}
}
