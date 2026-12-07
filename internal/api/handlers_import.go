package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/yyhoworks/netgate/internal/integration/lucky"
	"github.com/yyhoworks/netgate/internal/store"
)

type luckyImportReq struct {
	BaseURL        string `json:"baseUrl"`
	OpenToken      string `json:"openToken"`
	ForceDisabled  bool   `json:"forceDisabled"`
	ClearDemoFirst bool   `json:"clearDemoFirst"`
}

func (s *Server) handleLuckyPreview(w http.ResponseWriter, r *http.Request) {
	var req luckyImportReq
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	fetched, err := lucky.FetchAll(r.Context(), req.BaseURL, req.OpenToken, req.ForceDisabled)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}

	existingHosts := map[string]bool{}
	existingPorts := map[string]bool{}
	if !req.ClearDemoFirst {
		if ps, err := s.store.ListProxies(s.now()); err == nil {
			for _, p := range ps {
				existingHosts[strings.ToLower(p.Host)] = true
			}
		}
		if ts, err := s.store.ListTunnels(); err == nil {
			for _, t := range ts {
				existingPorts[fmt.Sprintf("%s:%d", t.Protocol, t.LanPort)] = true
			}
		}
	}

	for i := range fetched.Proxies {
		fetched.Proxies[i].Exists = existingHosts[strings.ToLower(fetched.Proxies[i].Host)]
	}
	for i := range fetched.Tunnels {
		key := fmt.Sprintf("%s:%d", fetched.Tunnels[i].Protocol, fetched.Tunnels[i].LanPort)
		fetched.Tunnels[i].Exists = existingPorts[key]
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"proxies":  fetched.Proxies,
		"tunnels":  fetched.Tunnels,
		"warnings": fetched.Warnings,
	})
}

func (s *Server) handleLuckyApply(w http.ResponseWriter, r *http.Request) {
	var req luckyImportReq
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	fetched, err := lucky.FetchAll(r.Context(), req.BaseURL, req.OpenToken, req.ForceDisabled)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	if len(fetched.Proxies) == 0 && len(fetched.Tunnels) == 0 {
		writeErr(w, http.StatusBadRequest, "未从 Lucky 解析到任何反代或打洞规则，已中止导入以保护现有配置")
		return
	}

	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	start := time.Now()
	now := s.now()
	backupID := ""
	if s.backups != nil {
		if snap, err := s.backups.Create("从 Lucky 迁移前自动备份"); err == nil {
			backupID = snap.ID
		}
	}

	if req.ClearDemoFirst {
		if err := s.store.ClearAllProxyAndTunnelRules(); err != nil {
			writeErr(w, http.StatusInternalServerError, "clear existing rules failed: "+err.Error())
			return
		}
	}

	existingHosts := map[string]bool{}
	if ps, err := s.store.ListProxies(now); err == nil {
		for _, p := range ps {
			existingHosts[strings.ToLower(p.Host)] = true
		}
	}

	impProxies, skipProxies := 0, 0
	for _, item := range fetched.Proxies {
		if existingHosts[strings.ToLower(item.Host)] {
			skipProxies++
			continue
		}
		en := item.WillEnable
		_, err := s.store.CreateProxy(store.ProxyRuleInput{
			Name:                  item.Name,
			Host:                  item.Host,
			ExtraHosts:            item.ExtraHosts,
			Target:                item.Target,
			Mode:                  item.Mode,
			Preset:                "Lucky导入",
			Enabled:               &en,
			Websocket:             item.Websocket,
			TLSInsecureSkipVerify: item.TLSInsecureSkipVerify,
			LanOnly:               item.LanOnly,
		}, now)
		if err != nil {
			skipProxies++
			continue
		}
		existingHosts[strings.ToLower(item.Host)] = true
		impProxies++
	}

	impTunnels, skipTunnels := 0, 0
	for _, item := range fetched.Tunnels {
		inserted, err := s.store.CreateTunnelIfMissing(store.TunnelRule{
			ID:            item.ID,
			Name:          item.Name,
			Protocol:      item.Protocol,
			LanPort:       item.LanPort,
			ForwardTarget: item.ForwardTarget,
			Enabled:       item.WillEnable,
			SyncTargets:   []string{"CF TXT", "TG"},
		})
		if err != nil || !inserted {
			skipTunnels++
		} else {
			impTunnels++
		}
	}

	if proxies, err := s.store.ListProxies(now); err == nil {
		_, _ = s.caddy.Apply(proxies, now)
	}

	msg := fmt.Sprintf("已安全导入 %d 条反代（跳过 %d）、%d 条打洞（跳过 %d）", impProxies, skipProxies, impTunnels, skipTunnels)
	if req.ForceDisabled {
		msg += "，全部保持停用态，零影响现网"
	}
	_ = s.store.AppendLog("SYS", "ok", msg, int(time.Since(start).Milliseconds()), now)

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"backupId":        backupID,
		"importedProxies": impProxies,
		"skippedProxies":  skipProxies,
		"importedTunnels": impTunnels,
		"skippedTunnels":  skipTunnels,
		"message":         msg,
	})
}
