package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/yyhoworks/netgate/internal/caddy"
	"github.com/yyhoworks/netgate/internal/ddns"
	"github.com/yyhoworks/netgate/internal/store"
)

func (s *Server) buildHealth() map[string]any {
	return map[string]any{
		"status":        "ok",
		"version":       s.version,
		"apiLevel":      APILevel,
		"memoryUsedMb":  runtimeMemoryMB() + 60,
		"memoryLimitMb": 217,
	}
}

func (s *Server) buildEngines(ctx context.Context) []store.EngineStatus {
	if s.engines != nil {
		return s.engines.InspectAll(ctx)
	}
	return []store.EngineStatus{
		{Name: "caddy", Version: "v2.11.9", LatestVersion: "v2.11.9", Running: false, MemoryMB: 34},
		{Name: "natter", Version: "2.2.1", LatestVersion: "2.2.1", Running: false, MemoryMB: 14},
		{Name: "ddns-go", Version: "v6.18.0", LatestVersion: "v6.18.0", Running: false, MemoryMB: 12},
	}
}

func (s *Server) buildCertStatus() store.CertStatus {
	st := caddy.InspectCertStatus(s.caddyDataDir, s.now())
	if st.Source == "demo" {
		if cfg, err := s.store.GetSettings(); err == nil && len(cfg.CertDomains) > 0 {
			st.PrimaryDomain = cfg.CertDomains[0]
			st.SanCount = len(cfg.CertDomains)
		}
	}
	return st
}

func (s *Server) resolveLocalIPv6() string {
	iface := "eth0"
	if cfg, err := s.store.GetSettings(); err == nil && cfg.NetInterface != "" {
		iface = cfg.NetInterface
	}
	if ip := ddns.DetectLocalGlobalIPv6(iface); ip != "" {
		return ip
	}
	return "2001:db8:cafe:1::be24:11ff:fe7f:db20"
}

func (s *Server) buildDdnsRecords(tunnels []store.TunnelRule) []store.DdnsRecord {
	cfg, _ := s.store.GetSettings()
	z := cfg.ZoneName
	if z == "" {
		z = s.zoneName
	}
	v6 := s.resolveLocalIPv6()
	out := make([]store.DdnsRecord, 0, 8)
	if cfg.DdnsIpv6Enabled {
		for _, host := range cfg.DdnsIpv6Domains {
			out = append(out, store.DdnsRecord{RecordType: "AAAA", Host: host, Value: v6, Source: "ddns-go", InSync: true})
		}
	}
	if cfg.DdnsIpv4Enabled {
		for _, host := range cfg.DdnsIpv4Domains {
			out = append(out, store.DdnsRecord{RecordType: "A", Host: host, Value: "自动公网 IPv4", Source: "ddns-go", InSync: true})
		}
	}

	hasCustomTunnelDNS := false
	for _, t := range tunnels {
		if len(t.DnsARecords) > 0 || len(t.DnsTxtRecords) > 0 {
			hasCustomTunnelDNS = true
			ipVal := t.PublicIP
			if ipVal == "" {
				ipVal = "等待打洞上报"
			}
			addrVal := "等待打洞上报"
			if t.PublicIP != "" && t.PublicPort > 0 {
				addrVal = fmt.Sprintf("%s:%d", t.PublicIP, t.PublicPort)
			}
			for _, host := range t.DnsARecords {
				out = append(out, store.DdnsRecord{RecordType: "A", Host: host, Value: ipVal, Source: "natter", InSync: t.PublicIP != ""})
			}
			for _, host := range t.DnsTxtRecords {
				out = append(out, store.DdnsRecord{RecordType: "TXT", Host: host, Value: addrVal, Source: "natter", InSync: t.PublicIP != "" && t.PublicPort > 0})
			}
		}
	}
	if !hasCustomTunnelDNS && len(tunnels) > 0 {
		webIP, webPort := "198.51.100.42", 38264
		ssIP, ssPort := "198.51.100.42", 38262
		wgIP, wgPort := "198.51.100.42", 37959
		for _, t := range tunnels {
			if !t.Enabled || t.PublicIP == "" {
				continue
			}
			switch t.ID {
			case "web":
				webIP, webPort = t.PublicIP, t.PublicPort
			case "ss":
				ssIP, ssPort = t.PublicIP, t.PublicPort
			case "wg":
				wgIP, wgPort = t.PublicIP, t.PublicPort
			}
		}
		out = append(out,
			store.DdnsRecord{RecordType: "A", Host: "*." + z, Value: webIP, Source: "natter", InSync: true},
			store.DdnsRecord{RecordType: "TXT", Host: "*.ipv4." + z, Value: fmt.Sprintf("%s:%d", webIP, webPort), Source: "natter", InSync: true},
			store.DdnsRecord{RecordType: "TXT", Host: "ss-gohome." + z, Value: fmt.Sprintf("%s:%d", ssIP, ssPort), Source: "natter", InSync: true},
			store.DdnsRecord{RecordType: "TXT", Host: "wg-gohome." + z, Value: fmt.Sprintf("%s:%d", wgIP, wgPort), Source: "natter", InSync: true},
		)
	}
	return out
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.buildHealth())
}

// Side-effect free read handler (expiry cleanup is solely driven by sweepExpiredTempRules).
func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	now := s.now()
	proxies, err := s.store.ListProxies(now)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	tunnels, err := s.store.ListTunnels()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	logs, err := s.store.ListLogs(8)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"health":      s.buildHealth(),
		"engines":     s.buildEngines(r.Context()),
		"proxies":     proxies,
		"tunnels":     tunnels,
		"ddnsRecords": s.buildDdnsRecords(tunnels),
		"cert":        s.buildCertStatus(),
		"logs":        logs,
	})
}

func (s *Server) handleListProxies(w http.ResponseWriter, _ *http.Request) {
	items, err := s.store.ListProxies(s.now())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleCreateProxy(w http.ResponseWriter, r *http.Request) {
	var in store.ProxyRuleInput
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	now := s.now()
	start := time.Now()
	created, err := s.store.CreateProxy(in, now)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.syncCaddyLocked(now, fmt.Sprintf("新增反代 %s (%s) 并重载 Caddy", created.Name, created.Host), start); err != nil {
		_ = s.store.DeleteProxy(created.ID)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateProxy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var patch store.ProxyRulePatch
	if err := decodeJSON(r, &patch); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	now := s.now()
	start := time.Now()
	prev, err := s.store.GetProxy(id, now)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	updated, err := s.store.UpdateProxy(id, patch, now)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	stateText := "停用"
	if updated.Enabled {
		stateText = "启用"
	}
	if err := s.syncCaddyLocked(now, fmt.Sprintf("反代 %s 已%s并重载 Caddy", updated.Name, stateText), start); err != nil {
		_ = s.store.RestoreProxyRow(prev)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteProxy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	now := s.now()
	start := time.Now()
	existing, err := s.store.GetProxy(id, now)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	if err := s.store.DeleteProxy(id); err != nil {
		mapStoreErr(w, err)
		return
	}
	if err := s.syncCaddyLocked(now, fmt.Sprintf("已删除反代 %s 并重载 Caddy", existing.Name), start); err != nil {
		_ = s.store.RestoreProxyRow(existing)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleTempOpenProxy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Minutes int `json:"minutes"`
	}
	if err := decodeJSON(r, &body); err != nil || body.Minutes < 0 || body.Minutes > 240 {
		writeErr(w, http.StatusBadRequest, "minutes must be between 0 and 240")
		return
	}
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	now := s.now()
	start := time.Now()
	prev, err := s.store.GetProxy(id, now)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	updated, err := s.store.SetProxyTempOpen(id, body.Minutes, now)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	msg := fmt.Sprintf("已立即关停临时入口 %s", updated.Name)
	if body.Minutes > 0 {
		msg = fmt.Sprintf("已临时放行 %s (%d 分钟)", updated.Name, body.Minutes)
	}
	if err := s.syncCaddyLocked(now, msg, start); err != nil {
		_ = s.store.RestoreProxyRow(prev)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleCaddyPreview(w http.ResponseWriter, _ *http.Request) {
	now := s.now()
	proxies, err := s.store.ListProxies(now)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	content, active, err := s.caddy.Preview(proxies, now)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"content":       content,
		"activeCount":   active,
		"generatedPath": s.caddy.GeneratedPath(),
	})
}

func (s *Server) syncCaddyLocked(now time.Time, logMsg string, started time.Time) error {
	proxies, err := s.store.ListProxies(now)
	if err != nil {
		return err
	}
	if _, err := s.caddy.Apply(proxies, now); err != nil {
		return err
	}
	_ = s.store.AppendLog("PROXY", "ok", logMsg, int(time.Since(started).Milliseconds()), now)
	return nil
}
