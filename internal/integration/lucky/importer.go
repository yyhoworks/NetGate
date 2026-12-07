package lucky

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type ProxyCandidate struct {
	Name                  string   `json:"name"`
	Host                  string   `json:"host"`
	ExtraHosts            []string `json:"extraHosts,omitempty"`
	Target                string   `json:"target"`
	Mode                  string   `json:"mode"`
	OriginalEnabled       bool     `json:"originalEnabled"`
	WillEnable            bool     `json:"willEnable"`
	Websocket             bool     `json:"websocket"`
	TLSInsecureSkipVerify bool     `json:"tlsInsecureSkipVerify"`
	LanOnly               bool     `json:"lanOnly"`
	Exists                bool     `json:"exists"`
}

type TunnelCandidate struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Protocol        string `json:"protocol"`
	LanPort         int    `json:"lanPort"`
	ForwardTarget   string `json:"forwardTarget"`
	OriginalEnabled bool   `json:"originalEnabled"`
	WillEnable      bool   `json:"willEnable"`
	Exists          bool   `json:"exists"`
}

type FetchResult struct {
	Proxies  []ProxyCandidate
	Tunnels  []TunnelCandidate
	Warnings []string
}

var (
	adminHintRe = regexp.MustCompile(`(?i)(pve|proxmox|nas|dsm|ikuai|router|openwrt|qb|qbittorrent|transmission|\btr\b|localdns|adguard|mesh)`)
	wsHintRe    = regexp.MustCompile(`(?i)(emby|jellyfin|abook|audiobook|pve|nas|dsm|novnc)`)
	idCleanRe   = regexp.MustCompile(`[^a-z0-9_-]+`)
)

// FetchAll performs strictly read-only GET calls against a Lucky OpenToken API.
// The openToken is kept in memory for this call only and is never logged or persisted.
func FetchAll(ctx context.Context, rawBaseURL, openToken string, forceDisabled bool) (FetchResult, error) {
	base, err := validateBaseURL(rawBaseURL)
	if err != nil {
		return FetchResult{}, err
	}
	tok := strings.TrimSpace(openToken)
	if tok == "" {
		return FetchResult{}, errors.New("Lucky OpenToken 不能为空")
	}

	cli := &http.Client{
		Timeout: 8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	out := FetchResult{
		Proxies:  []ProxyCandidate{},
		Tunnels:  []TunnelCandidate{},
		Warnings: []string{},
	}

	// 1. Reverse proxy rules
	if raw, err := getJSON(ctx, cli, base+"/api/webservice/rules", tok); err != nil {
		out.Warnings = append(out.Warnings, "读取反向代理规则失败："+err.Error())
	} else {
		out.Proxies = parseWebServiceRules(raw, forceDisabled)
	}

	// 2. STUN hole-punching rules
	if raw, err := getJSON(ctx, cli, base+"/api/stunrulelist", tok); err != nil {
		out.Warnings = append(out.Warnings, "读取 STUN 穿透规则失败："+err.Error())
	} else {
		out.Tunnels = parseStunRules(raw, forceDisabled)
	}

	if len(out.Proxies) == 0 && len(out.Tunnels) == 0 && len(out.Warnings) > 0 {
		return out, errors.New(strings.Join(out.Warnings, "；"))
	}
	return out, nil
}

func validateBaseURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("Lucky 地址格式无效（需以 http:// 或 https:// 开头，如有安全入口请一并带上）")
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func getJSON(ctx context.Context, cli *http.Client, endpoint, token string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("openToken", token)
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, errors.New("OpenToken 无效或未开启")
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.New("接口 404（请确认是否漏填 Lucky 安全入口路径）")
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}

func parseWebServiceRules(raw []byte, forceDisabled bool) []ProxyCandidate {
	var env map[string]any
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil
	}
	list := extractSlice(env, "list", "ruleList", "data")
	seenHost := map[string]bool{}
	var out []ProxyCandidate

	for _, item := range list {
		ruleMap, ok := item.(map[string]any)
		if !ok {
			continue
		}
		parentEnabled := readBool(ruleMap, true, "Enable", "enable")
		subs := extractSlice(ruleMap, "ProxyList", "SubRules", "proxyList", "subRules")
		for _, sub := range subs {
			sm, ok := sub.(map[string]any)
			if !ok {
				continue
			}
			allHosts := allStrings(sm, "Domains", "FrontEndDomains", "domains", "Domain", "domain")
			host := ""
			var extraHosts []string
			if len(allHosts) > 0 {
				host = strings.TrimSpace(strings.ToLower(allHosts[0]))
				for _, eh := range allHosts[1:] {
					eh = strings.TrimSpace(strings.ToLower(eh))
					if eh != "" && eh != host {
						extraHosts = append(extraHosts, eh)
					}
				}
			}
			target := firstString(sm, "Locations", "BackendAddr", "locations", "DefaultAddr", "target")
			target = strings.TrimSpace(target)
			if host == "" || target == "" || seenHost[host] {
				continue
			}
			seenHost[host] = true
			name := firstString(sm, "Remark", "Name", "remark", "name")
			if name == "" {
				name = strings.Split(host, ".")[0]
			}
			origEn := parentEnabled && readBool(sm, true, "Enable", "enable")
			mode := "always"
			if adminHintRe.MatchString(name) || adminHintRe.MatchString(host) {
				mode = "admin"
			}
			out = append(out, ProxyCandidate{
				Name:                  name,
				Host:                  host,
				ExtraHosts:            extraHosts,
				Target:                target,
				Mode:                  mode,
				OriginalEnabled:       origEn,
				WillEnable:            origEn && !forceDisabled,
				Websocket:             wsHintRe.MatchString(name) || wsHintRe.MatchString(host),
				TLSInsecureSkipVerify: strings.HasPrefix(strings.ToLower(target), "https://"),
			})
		}
	}
	return out
}

func parseStunRules(raw []byte, forceDisabled bool) []TunnelCandidate {
	var env map[string]any
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil
	}
	list := extractSlice(env, "list", "ruleList", "data")
	var out []TunnelCandidate
	for idx, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name := firstString(m, "Name", "Remark", "name", "remark")
		if name == "" {
			name = fmt.Sprintf("stun-%d", idx+1)
		}
		proto := strings.ToUpper(firstString(m, "Type", "Protocol", "Network", "type"))
		if strings.Contains(proto, "UDP") {
			proto = "UDP"
		} else {
			proto = "TCP"
		}
		lanPort := readInt(m, "ListenPort", "BindPort", "LocalPort", "listenPort")
		if lanPort <= 0 {
			continue
		}
		targetHost := firstString(m, "TargetAddr", "ForwardAddr", "TargetIP", "targetAddr")
		targetPort := readInt(m, "TargetPort", "ForwardPort", "targetPort")
		forward := targetHost
		if targetHost != "" && targetPort > 0 && !strings.Contains(targetHost, ":") {
			forward = fmt.Sprintf("%s:%d", targetHost, targetPort)
		}
		if forward == "" {
			forward = fmt.Sprintf("127.0.0.1:%d", lanPort)
		}
		origEn := readBool(m, false, "Enable", "enable")
		slug := strings.Trim(idCleanRe.ReplaceAllString(strings.ToLower(name), "-"), "-")
		if slug == "" {
			slug = fmt.Sprintf("stun-%d", lanPort)
		}
		out = append(out, TunnelCandidate{
			ID:              "lk-" + slug,
			Name:            name,
			Protocol:        proto,
			LanPort:         lanPort,
			ForwardTarget:   forward,
			OriginalEnabled: origEn,
			WillEnable:      origEn && !forceDisabled,
		})
	}
	return out
}

func extractSlice(m map[string]any, keys ...string) []any {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.([]any); ok {
				return s
			}
		}
	}
	return nil
}

func allStrings(m map[string]any, keys ...string) []string {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case string:
			if strings.TrimSpace(t) != "" {
				return strings.Fields(strings.ReplaceAll(t, ",", " "))
			}
		case []any:
			var out []string
			for _, elem := range t {
				if s, ok := elem.(string); ok && strings.TrimSpace(s) != "" {
					out = append(out, strings.TrimSpace(s))
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	return nil
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case string:
			if strings.TrimSpace(t) != "" {
				return strings.TrimSpace(t)
			}
		case []any:
			for _, elem := range t {
				if s, ok := elem.(string); ok && strings.TrimSpace(s) != "" {
					return strings.TrimSpace(s)
				}
			}
		}
	}
	return ""
}

func readBool(m map[string]any, fallback bool, keys ...string) bool {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if b, ok := v.(bool); ok {
				return b
			}
		}
	}
	return fallback
}

func readInt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if f, ok := v.(float64); ok {
				return int(f)
			}
		}
	}
	return 0
}
