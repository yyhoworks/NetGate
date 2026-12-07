package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/yyhoworks/netgate/internal/caddy"
	"github.com/yyhoworks/netgate/internal/ddns"
	"github.com/yyhoworks/netgate/internal/pipeline"
	"github.com/yyhoworks/netgate/internal/store"
)

func (s *Server) handleListTunnels(w http.ResponseWriter, _ *http.Request) {
	items, err := s.store.ListTunnels()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleCreateTunnel(w http.ResponseWriter, r *http.Request) {
	var in store.TunnelRuleInput
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	created, err := s.store.CreateTunnel(in)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = s.store.AppendLog("STUN", "ok", fmt.Sprintf("新增打洞通道 %s (%s :%d -> %s)", created.Name, created.Protocol, created.LanPort, created.ForwardTarget), 8, s.now())
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateTunnel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var patch store.TunnelRulePatch
	if err := decodeJSON(r, &patch); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	updated, err := s.store.UpdateTunnel(id, patch)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	stateText := "已更新"
	if patch.Enabled != nil && patch.Name == nil && patch.ForwardTarget == nil && patch.StunServer == nil && patch.DnsARecords == nil && patch.DnsTxtRecords == nil {
		if updated.Enabled {
			stateText = "已启用"
		} else {
			stateText = "已停用"
		}
	}
	_ = s.store.AppendLog("STUN", "info", fmt.Sprintf("通道 %s %s（%s :%d -> %s）", updated.Name, stateText, updated.Protocol, updated.LanPort, updated.ForwardTarget), 8, s.now())
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteTunnel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	existing, err := s.store.GetTunnel(id)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	if err := s.store.DeleteTunnel(id); err != nil {
		mapStoreErr(w, err)
		return
	}
	_ = s.store.AppendLog("STUN", "info", fmt.Sprintf("已删除打洞通道 %s", existing.Name), 6, s.now())
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleTunnelHook(w http.ResponseWriter, r *http.Request) {
	if s.pipeline == nil {
		writeErr(w, http.StatusServiceUnavailable, "pipeline not initialized")
		return
	}
	var in pipeline.HookInput
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	res, err := s.pipeline.HandleTunnelHook(r.Context(), in)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListDdnsRecords(w http.ResponseWriter, _ *http.Request) {
	tunnels, err := s.store.ListTunnels()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"syncedAt":  s.now().Format("15:04"),
		"localIpv6": s.resolveLocalIPv6(),
		"items":     s.buildDdnsRecords(tunnels),
	})
}

func (s *Server) handleDdnsSync(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Mode string `json:"mode"`
	}
	if err := decodeJSON(r, &body); err != nil || (body.Mode != "sync" && body.Mode != "diff") {
		writeErr(w, http.StatusBadRequest, "mode must be sync or diff")
		return
	}
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	start := time.Now()
	cfReady := s.cf != nil && s.cf.Configured()

	if body.Mode == "diff" {
		if !cfReady {
			msg := "未配置 CF_API_TOKEN，仅校验本地生成配置（未访问远端 Cloudflare）"
			_ = s.store.AppendLog("DDNS", "info", msg, int(time.Since(start).Milliseconds()), s.now())
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "dryRun": true})
			return
		}
		tunnels, _ := s.store.ListTunnels()
		records := s.buildDdnsRecords(tunnels)
		matched := 0
		for _, rec := range records {
			ok, err := s.cf.CheckRecordMatches(r.Context(), s.zoneName, rec.RecordType, rec.Host, rec.Value)
			if err == nil && ok {
				matched++
			}
		}
		msg := fmt.Sprintf("远端 Cloudflare 实时对账完成：%d / %d 条一致", matched, len(records))
		_ = s.store.AppendLog("DDNS", "info", msg, int(time.Since(start).Milliseconds()), s.now())
		writeJSON(w, http.StatusOK, map[string]any{"ok": matched == len(records), "message": msg, "dryRun": false})
		return
	}

	if s.ddns != nil {
		if err := s.ddns.Apply(); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	msg := "已原子写入 data/gen/ddns-go.yaml（未配置 CF_API_TOKEN，云端写入跳过）"
	if cfReady {
		msg = "已原子写入 data/gen/ddns-go.yaml（ddns-go 将按周期自动同步 IPv6）"
	}
	_ = s.store.AppendLog("DDNS", "info", msg, int(time.Since(start).Milliseconds()), s.now())
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": msg,
		"dryRun":  !cfReady,
	})
}

func (s *Server) handleDdnsPreview(w http.ResponseWriter, _ *http.Request) {
	if s.ddns == nil {
		writeErr(w, http.StatusServiceUnavailable, "ddns manager not initialized")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"content":       s.ddns.PreviewYAML(),
		"generatedPath": s.ddns.GeneratedPath(),
	})
}

func (s *Server) handleCertStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.buildCertStatus())
}

func (s *Server) handleCertRenew(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Force bool `json:"force"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	cert := s.buildCertStatus()
	msg := fmt.Sprintf("证书只读巡检完成（剩余 %d 天，Caddy 自动续期窗口为到期前 30 天）", cert.DaysRemaining)
	if body.Force {
		msg = "当前版本仅执行证书巡检；强制重签请通过 Caddy ACME 维护指令执行（未修改证书文件）"
	}
	_ = s.store.AppendLog("TLS", "info", msg, 18, s.now())
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": msg,
		"dryRun":  true,
	})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, _ *http.Request) {
	cfg, err := s.store.GetSettings()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if s.secrets != nil {
		cfg.CloudflareTokenConfigured = s.secrets.Get("CF_API_TOKEN") != ""
		cfg.TelegramConfigured = s.secrets.Get("TG_BOT_TOKEN") != ""
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var in store.Settings
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	saved, err := s.store.SaveSettings(in)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	secretUpdates := map[string]string{}
	if in.CloudflareToken != "" {
		secretUpdates["CF_API_TOKEN"] = in.CloudflareToken
	}
	if in.TelegramBotToken != "" {
		secretUpdates["TG_BOT_TOKEN"] = in.TelegramBotToken
	}
	if in.TelegramChatID != "" {
		secretUpdates["TG_CHAT_ID"] = in.TelegramChatID
	}
	if s.secrets != nil && len(secretUpdates) > 0 {
		if err := s.secrets.SetMany(secretUpdates); err != nil {
			writeErr(w, http.StatusInternalServerError, "persist secrets failed: "+err.Error())
			return
		}
	}

	// Hot-apply zone, cert domains, listen ports, DDNS config, and Cloudflare token immediately without restart
	s.zoneName = saved.ZoneName
	if s.caddy != nil {
		s.caddy.UpdateOptions(caddy.RenderOptions{
			AcmeEmail:     saved.AcmeEmail,
			WildcardHosts: saved.CertDomains,
			Ports:         saved.ListenPorts,
		})
		if proxies, err := s.store.ListProxies(s.now()); err == nil {
			if _, err := s.caddy.Apply(proxies, s.now()); err != nil {
				writeErr(w, http.StatusInternalServerError, "设置已保存，但重新渲染/校验 Caddyfile 失败: "+err.Error())
				return
			}
		}
	}
	if s.pipeline != nil {
		s.pipeline.SetZone(saved.ZoneName)
	}
	cfTok := ""
	if s.secrets != nil {
		cfTok = s.secrets.Get("CF_API_TOKEN")
		saved.CloudflareTokenConfigured = cfTok != ""
		saved.TelegramConfigured = s.secrets.Get("TG_BOT_TOKEN") != ""
	}
	if s.cf != nil && cfTok != "" {
		s.cf.SetToken(cfTok)
	}
	if s.ddns != nil {
		s.ddns.SetFullConfig(ddns.Config{
			NetInterface: saved.NetInterface,
			CFToken:      cfTok,
			TTL:          saved.DdnsTtl,
			IPv6Enabled:  saved.DdnsIpv6Enabled,
			IPv6GetType:  saved.DdnsIpv6GetType,
			IPv6URL:      saved.DdnsIpv6Url,
			IPv6Reg:      saved.DdnsIpv6Reg,
			IPv6Domains:  saved.DdnsIpv6Domains,
			IPv4Enabled:  saved.DdnsIpv4Enabled,
			IPv4GetType:  saved.DdnsIpv4GetType,
			IPv4URL:      saved.DdnsIpv4Url,
			IPv4Domains:  saved.DdnsIpv4Domains,
		})
		if err := s.ddns.Apply(); err != nil {
			writeErr(w, http.StatusInternalServerError, "设置已保存，但写入 ddns-go.yaml 失败: "+err.Error())
			return
		}
	}

	_ = s.store.AppendLog("SYS", "ok", "系统与凭据配置已保存并热生效（主域名 "+saved.ZoneName+"）", 16, s.now())
	writeJSON(w, http.StatusOK, saved)
}
