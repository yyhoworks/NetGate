package store

import (
	"encoding/json"
	"time"
)

// SeedDemoIfEmpty populates sanitized demo records for local development and UI previews.
func (s *Store) SeedDemoIfEmpty(now time.Time) error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM proxy_rules`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	proxies := []struct {
		id, name, host, target, mode, preset string
		enabled, ws, tlsIns                  bool
	}{
		{"emby", "Emby", "emby.example.com", "http://192.168.1.10:8096", "always", "Emby", true, true, false},
		{"abook", "Audiobookshell", "abook.example.com", "http://192.168.1.10:13378", "always", "WebSocket", true, true, false},
		{"mp", "MoviePilot", "mp.example.com", "http://192.168.1.10:3000", "always", "SPA", true, false, false},
		{"olist", "OpenList", "olist.example.com", "http://192.168.1.10:5244", "always", "文件下载", true, false, false},
		{"music", "Navidrome", "music.example.com", "http://192.168.1.10:4533", "always", "流媒体", true, false, false},
		{"nav", "导航页", "nav.example.com", "http://192.168.1.10:8080", "always", "静态页", true, false, false},
		{"pve", "PVE 宿主机", "pve.example.com", "https://192.168.1.20:8006", "admin", "PVE 宿主机", false, true, true},
		{"nas", "群晖 NAS", "nas.example.com", "https://192.168.1.10:5001", "admin", "群晖 NAS", false, true, true},
		{"ikuai", "爱快路由", "ikuai.example.com", "http://192.168.1.1:80", "admin", "爱快路由", false, false, false},
		{"qb", "qBittorrent", "qb.example.com", "http://192.168.1.10:8085", "admin", "qBittorrent", false, false, false},
		{"trweb", "TR 面板", "tr.example.com", "http://192.168.1.10:9091", "other", "BT 面板", false, false, false},
		{"dns", "LocalDNS", "dns.example.com", "http://192.168.1.2:9099", "other", "管理面板", false, false, false},
		{"mesh", "组网面板", "mesh.example.com", "http://192.168.1.15:8443", "other", "管理面板", false, false, false},
		{"git", "内网 Git", "git.example.com", "http://192.168.1.10:3001", "other", "Git", false, false, false},
	}

	for idx, p := range proxies {
		if _, err := s.db.Exec(`
			INSERT INTO proxy_rules (id, name, host, target, mode, enabled, temp_until, preset, websocket, tls_insecure, sort_order, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?)`,
			p.id, p.name, p.host, p.target, p.mode, boolToInt(p.enabled), p.preset,
			boolToInt(p.ws), boolToInt(p.tlsIns), idx+1, now.Unix()); err != nil {
			return err
		}
	}

	tunnels := []TunnelRule{
		{ID: "web", Name: "Web 反代入口", Protocol: "TCP", LanPort: 18888, PublicIP: "198.51.100.42", PublicPort: 38264, ForwardTarget: "192.168.1.12:6888", Enabled: true, SyncTargets: []string{"CF A/TXT", "跳板机", "TG"}},
		{ID: "ss", Name: "SS 回家", Protocol: "TCP", LanPort: 23000, PublicIP: "198.51.100.42", PublicPort: 38262, ForwardTarget: "192.168.1.2:33143", Enabled: true, SyncTargets: []string{"CF TXT", "TG"}},
		{ID: "wg", Name: "WG 回家", Protocol: "UDP", LanPort: 25000, PublicIP: "198.51.100.42", PublicPort: 37959, ForwardTarget: "192.168.1.1:50000", Enabled: true, SyncTargets: []string{"CF TXT", "TG"}},
		{ID: "ipf", Name: "iperf3 测速", Protocol: "TCP", LanPort: 25201, PublicIP: "", PublicPort: 0, ForwardTarget: "192.168.1.10:5201", Enabled: false, SyncTargets: []string{"TG"}},
		{ID: "hy", Name: "HY 备用", Protocol: "UDP", LanPort: 25443, PublicIP: "", PublicPort: 0, ForwardTarget: "192.168.1.2:2443", Enabled: false, SyncTargets: []string{"CF TXT"}},
		{ID: "tr", Name: "Transmission", Protocol: "TCP", LanPort: 25141, PublicIP: "", PublicPort: 0, ForwardTarget: "192.168.1.10:51413", Enabled: false, SyncTargets: []string{"TG"}},
	}
	for _, t := range tunnels {
		b, _ := json.Marshal(t.SyncTargets)
		if _, err := s.db.Exec(`
			INSERT INTO tunnel_rules (id, name, protocol, lan_port, public_ip, public_port, forward_target, enabled, sync_targets_json)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			t.ID, t.Name, t.Protocol, t.LanPort, t.PublicIP, t.PublicPort, t.ForwardTarget, boolToInt(t.Enabled), string(b)); err != nil {
			return err
		}
	}

	_ = s.AppendLog("TLS", "ok", "泛域名证书（5 SAN）健康巡检通过，剩余 68 天", 44, now.Add(-2*time.Hour))
	_ = s.AppendLog("DDNS", "info", "本机 eth0 公网 IPv6 与 Cloudflare 2 条 AAAA 记录一致", 92, now.Add(-12*time.Minute))
	_ = s.AppendLog("STUN", "ok", "Web / SS / WG 3 路公网通道保活在线，爱快静态内核 DNAT 直通正常", 198, now)
	return nil
}
