package api

import (
	"fmt"
	"net/http"
	"time"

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

func (s *Server) buildEngines() []store.EngineStatus {
	return []store.EngineStatus{
		{Name: "caddy", Version: "v2.11.9", LatestVersion: "v2.12.0", Running: true, MemoryMB: 34},
		{Name: "natter", Version: "2.2.1", LatestVersion: "2.2.1", Running: true, MemoryMB: 14},
		{Name: "ddns-go", Version: "v6.18.0", LatestVersion: "v6.18.0", Running: true, MemoryMB: 12},
	}
}

func (s *Server) buildCertStatus() store.CertStatus {
	return store.CertStatus{
		PrimaryDomain: "*.example.com",
		SanCount:      5,
		DaysRemaining: 68,
		ExpiresAt:     "2027-02-14",
		Issuer:        "Let's Encrypt · Cloudflare DNS-01",
	}
}

func (s *Server) buildDdnsRecords(tunnels []store.TunnelRule) []store.DdnsRecord {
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
	return []store.DdnsRecord{
		{RecordType: "AAAA", Host: "*.example.com", Value: "2001:db8:cafe:1::be24:11ff:fe7f:db20", Source: "ddns-go", InSync: true},
		{RecordType: "AAAA", Host: "*.ipv6.example.com", Value: "2001:db8:cafe:1::be24:11ff:fe7f:db20", Source: "ddns-go", InSync: true},
		{RecordType: "A", Host: "*.example.com", Value: webIP, Source: "natter", InSync: true},
		{RecordType: "TXT", Host: "*.ipv4.example.com", Value: fmt.Sprintf("%s:%d", webIP, webPort), Source: "natter", InSync: true},
		{RecordType: "TXT", Host: "ss-gohome.example.com", Value: fmt.Sprintf("%s:%d", ssIP, ssPort), Source: "natter", InSync: true},
		{RecordType: "TXT", Host: "wg-gohome.example.com", Value: fmt.Sprintf("%s:%d", wgIP, wgPort), Source: "natter", InSync: true},
		{RecordType: "A", Host: "home.example.com", Value: webIP, Source: "natter", InSync: true},
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.buildHealth())
}

func (s *Server) handleOverview(w http.ResponseWriter, _ *http.Request) {
	now := s.now()
	_, _ = s.store.ExpireTempProxies(now)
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
		"engines":     s.buildEngines(),
		"proxies":     proxies,
		"tunnels":     tunnels,
		"ddnsRecords": s.buildDdnsRecords(tunnels),
		"cert":        s.buildCertStatus(),
		"logs":        logs,
	})
}

func (s *Server) handleListProxies(w http.ResponseWriter, _ *http.Request) {
	now := s.now()
	_, _ = s.store.ExpireTempProxies(now)
	items, err := s.store.ListProxies(now)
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
	now := s.now()
	start := time.Now()
	created, err := s.store.CreateProxy(in, now)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.syncCaddy(now, fmt.Sprintf("新增反代 %s (%s) 并重载 Caddy", created.Name, created.Host), start); err != nil {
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
	now := s.now()
	start := time.Now()
	updated, err := s.store.UpdateProxy(id, patch, now)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	stateText := "停用"
	if updated.Enabled {
		stateText = "启用"
	}
	if err := s.syncCaddy(now, fmt.Sprintf("反代 %s 已%s并重载 Caddy", updated.Name, stateText), start); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteProxy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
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
	if err := s.syncCaddy(now, fmt.Sprintf("已删除反代 %s 并重载 Caddy", existing.Name), start); err != nil {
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
	now := s.now()
	start := time.Now()
	updated, err := s.store.SetProxyTempOpen(id, body.Minutes, now)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	msg := fmt.Sprintf("已立即关停临时入口 %s", updated.Name)
	if body.Minutes > 0 {
		msg = fmt.Sprintf("已临时放行 %s (%d 分钟)", updated.Name, body.Minutes)
	}
	if err := s.syncCaddy(now, msg, start); err != nil {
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

func (s *Server) handleListTunnels(w http.ResponseWriter, _ *http.Request) {
	items, err := s.store.ListTunnels()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleListDdnsRecords(w http.ResponseWriter, _ *http.Request) {
	tunnels, err := s.store.ListTunnels()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"syncedAt": s.now().Format("15:04"),
		"items":    s.buildDdnsRecords(tunnels),
	})
}

func (s *Server) handleCertStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.buildCertStatus())
}

func (s *Server) handleGetSettings(w http.ResponseWriter, _ *http.Request) {
	cfg, err := s.store.GetSettings()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var in store.Settings
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	saved, err := s.store.SaveSettings(in)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.store.AppendLog("SYS", "ok", "系统集成设置已原子保存", 12, s.now())
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) syncCaddy(now time.Time, logMsg string, started time.Time) error {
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
