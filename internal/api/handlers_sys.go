package api

import (
	"fmt"
	"net/http"
	"time"
)

func (s *Server) handleListEngines(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"items": s.buildEngines(r.Context()),
	})
}

func (s *Server) handleCheckEngine(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name != "caddy" && name != "natter" && name != "ddns-go" {
		writeErr(w, http.StatusBadRequest, "unsupported engine name")
		return
	}
	engines := s.buildEngines(r.Context())
	for _, e := range engines {
		if e.Name == name {
			msg := fmt.Sprintf("%s 当前版本 %s（已是最新稳定基线）", e.Name, e.Version)
			if e.LatestVersion != "" && e.LatestVersion != e.Version {
				msg = fmt.Sprintf("%s 当前 %s，发现新版 %s（可原子升级并自动备份旧二进制）", e.Name, e.Version, e.LatestVersion)
			}
			_ = s.store.AppendLog("SYS", "info", msg, 35, s.now())
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":      true,
				"message": msg,
				"dryRun":  e.BinaryPath == "",
			})
			return
		}
	}
	writeErr(w, http.StatusNotFound, "engine not found")
}

func (s *Server) handleListBackups(w http.ResponseWriter, _ *http.Request) {
	if s.backups == nil {
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return
	}
	items, err := s.backups.List()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleCreateBackup(w http.ResponseWriter, r *http.Request) {
	if s.backups == nil {
		writeErr(w, http.StatusServiceUnavailable, "backup manager not initialized")
		return
	}
	var body struct {
		Note string `json:"note"`
	}
	if r.Body != nil {
		_ = decodeJSON(r, &body)
	}
	start := time.Now()
	snap, err := s.backups.Create(body.Note)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = s.store.AppendLog("SYS", "ok", fmt.Sprintf("已创建版本快照 %s（%s）", snap.ID, snap.Note), int(time.Since(start).Milliseconds()), s.now())
	writeJSON(w, http.StatusCreated, snap)
}

func (s *Server) handleRestoreBackup(w http.ResponseWriter, r *http.Request) {
	if s.backups == nil {
		writeErr(w, http.StatusServiceUnavailable, "backup manager not initialized")
		return
	}
	id := r.PathValue("id")
	start := time.Now()
	safety, err := s.backups.Restore(id)
	if err != nil {
		mapStoreErr(w, err)
		return
	}
	now := s.now()
	if proxies, err := s.store.ListProxies(now); err == nil {
		_, _ = s.caddy.Apply(proxies, now)
	}
	if s.ddns != nil {
		_ = s.ddns.Apply()
	}
	msg := fmt.Sprintf("已回滚至快照 %s（已自动留存回滚前快照 %s）", id, safety.ID)
	_ = s.store.AppendLog("SYS", "warn", msg, int(time.Since(start).Milliseconds()), now)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": msg,
		"dryRun":  false,
	})
}
