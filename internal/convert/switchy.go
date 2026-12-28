package convert

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

// SwitchyBackup 表示解析后的 SwitchySharp 备份数据。
type SwitchyBackup struct {
	Profiles        map[string]SwitchyProfile
	Config          SwitchyConfig
	Rules           []SwitchyRule // 保持原始顺序
	SelectedProfile SwitchyProfile
	DefaultRule     SwitchyRule
	QuickSwitch     []string
}

// SwitchyProfile 表示 SwitchySharp 的代理情景。
type SwitchyProfile struct {
	Name            string `json:"name"`
	ProxyMode       string `json:"proxyMode"`
	ProxyHTTP       string `json:"proxyHttp"`
	UseSameProxy    bool   `json:"useSameProxy"`
	ProxyHTTPS      string `json:"proxyHttps"`
	ProxyFtp        string `json:"proxyFtp"`
	ProxySocks      string `json:"proxySocks"`
	SocksVersion    int    `json:"socksVersion"`
	ProxyExceptions string `json:"proxyExceptions"`
	ProxyConfigURL  string `json:"proxyConfigUrl"`
	Color           string `json:"color"`
	ID              string `json:"id"`
}

// SwitchyRule 表示 SwitchySharp 的一条 URL 规则。
type SwitchyRule struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URLPattern  string `json:"urlPattern"`
	PatternType string `json:"patternType"`
	ProfileID   string `json:"profileId"`
}

// SwitchyConfig 表示 SwitchySharp 的全局配置（只保留会用到的字段）。
type SwitchyConfig struct {
	ProxyMode             string `json:"proxyMode"`
	SwitchRules           bool   `json:"switchRules"`
	RuleListEnabled       bool   `json:"ruleListEnabled"`
	RuleListProfileID     string `json:"ruleListProfileId"`
	RuleListURL           string `json:"ruleListUrl"`
	RuleListReload        string `json:"ruleListReload"`
	StartupProfileID      string `json:"startupProfileId"`
	QuickSwitch           bool   `json:"quickSwitch"`
	MonitorProxyChanges   bool   `json:"monitorProxyChanges"`
	PreventProxyChanges   bool   `json:"preventProxyChanges"`
	ConfirmDeletion       bool   `json:"confirmDeletion"`
	RefreshTab            bool   `json:"refreshTab"`
}

// ParseSwitchy 解析 SwitchySharp 备份（Base64 + 双层 JSON）。
func ParseSwitchy(data []byte) (*SwitchyBackup, error) {
	text := strings.TrimSpace(string(data))
	if text == "" {
		return nil, fmt.Errorf("输入为空")
	}

	// 先尝试 Base64 解码；如果失败，再尝试直接当 JSON（兼容性）
	rawJSON, err := decodeMaybeBase64(text)
	if err != nil {
		return nil, fmt.Errorf("Base64 解码失败: %w", err)
	}

	var outer map[string]string
	if err := json.Unmarshal(rawJSON, &outer); err != nil {
		return nil, fmt.Errorf("解析外层 JSON 失败: %w", err)
	}

	bak := &SwitchyBackup{
		Profiles: map[string]SwitchyProfile{},
	}

	if v, ok := outer["profiles"]; ok && strings.TrimSpace(v) != "" {
		if err := json.Unmarshal([]byte(v), &bak.Profiles); err != nil {
			return nil, fmt.Errorf("解析 profiles 失败: %w", err)
		}
	}
	if v, ok := outer["config"]; ok && strings.TrimSpace(v) != "" {
		if err := json.Unmarshal([]byte(v), &bak.Config); err != nil {
			return nil, fmt.Errorf("解析 config 失败: %w", err)
		}
	}
	if v, ok := outer["rules"]; ok && strings.TrimSpace(v) != "" {
		rules, err := parseRulesOrdered([]byte(v))
		if err != nil {
			return nil, fmt.Errorf("解析 rules 失败: %w", err)
		}
		bak.Rules = rules
	}
	if v, ok := outer["selectedProfile"]; ok && strings.TrimSpace(v) != "" {
		if err := json.Unmarshal([]byte(v), &bak.SelectedProfile); err != nil {
			return nil, fmt.Errorf("解析 selectedProfile 失败: %w", err)
		}
	}
	if v, ok := outer["defaultRule"]; ok && strings.TrimSpace(v) != "" {
		if err := json.Unmarshal([]byte(v), &bak.DefaultRule); err != nil {
			return nil, fmt.Errorf("解析 defaultRule 失败: %w", err)
		}
	}
	if v, ok := outer["quickSwitchProfiles"]; ok && strings.TrimSpace(v) != "" {
		if err := json.Unmarshal([]byte(v), &bak.QuickSwitch); err != nil {
			// 兼容：有些版本可能不是字符串数组，忽略解析错误
			bak.QuickSwitch = []string{}
		}
	}

	return bak, nil
}

func decodeMaybeBase64(text string) ([]byte, error) {
	// 先尝试标准 Base64
	if b, err := base64.StdEncoding.DecodeString(text); err == nil {
		// 确认解码后像 JSON
		if len(b) > 0 && (b[0] == '{' || b[0] == '[') {
			return b, nil
		}
	}
	// 尝试 RawStdEncoding / URL 编码
	for _, enc := range []*base64.Encoding{
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		if b, err := enc.DecodeString(text); err == nil {
			if len(b) > 0 && (b[0] == '{' || b[0] == '[') {
				return b, nil
			}
		}
	}
	// 也许本身就是 JSON
	trimmed := strings.TrimSpace(text)
	if strings.HasPrefix(trimmed, "{") {
		return []byte(trimmed), nil
	}
	return nil, fmt.Errorf("无法识别的输入格式")
}

// parseRulesOrdered 按 JSON 对象中的原始顺序解析规则。
func parseRulesOrdered(data []byte) ([]SwitchyRule, error) {
	dec := json.NewDecoder(strings.NewReader(string(data)))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil, fmt.Errorf("rules 不是 JSON 对象")
	}

	var rules []SwitchyRule
	for dec.More() {
		// key
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		_, _ = keyTok.(string)

		var r SwitchyRule
		if err := dec.Decode(&r); err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}

	// consume closing '}'
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return rules, nil
}
