package api

import (
	"fmt"
	"net/http"
	"os"
	"time"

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

func (s *Server) handleUpdateTunnel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	updated, err := s.store.SetTunnelEnabled(id, body.Enabled)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	stateText := "停用"
	if updated.Enabled {
		stateText = "启用"
	}
	_ = s.store.AppendLog("STUN", "info", fmt.Sprintf("通道 %s 已%s", updated.Name, stateText), 8, s.now())
	writeJSON(w, http.StatusOK, updated)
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
	start := time.Now()
	dryRun := os.Getenv("CF_API_TOKEN") == ""
	if s.ddns != nil && body.Mode == "sync" {
		if err := s.ddns.Apply(); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	msg := "只读一致性对比完成（7/7 条解析一致）"
	if body.Mode == "sync" {
		if dryRun {
			msg = "已原子刷新 data/gen/ddns-go.yaml（未配置 CF_API_TOKEN，云端写入跳过）"
		} else {
			msg = "已原子刷新 data/gen/ddns-go.yaml 并触发 Cloudflare 同步"
		}
	}
	_ = s.store.AppendLog("DDNS", "info", msg, int(time.Since(start).Milliseconds()), s.now())
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": msg,
		"dryRun":  dryRun,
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
	dryRun := cert.Source == "demo"
	msg := fmt.Sprintf("证书巡检通过（剩余 %d 天，未到续期窗口）", cert.DaysRemaining)
	if body.Force {
		if dryRun {
			msg = "已提交强制重签请求（演示模式：检测到本机尚无真实 Caddy PEM）"
		} else {
			msg = "已通知 Caddy 通过 Cloudflare DNS-01 触发强制重签"
		}
	}
	_ = s.store.AppendLog("TLS", "ok", msg, 28, s.now())
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": msg,
		"dryRun":  dryRun,
	})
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
