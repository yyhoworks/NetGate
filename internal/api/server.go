package api

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/yyhoworks/netgate/internal/caddy"
	"github.com/yyhoworks/netgate/internal/ddns"
	"github.com/yyhoworks/netgate/internal/pipeline"
	"github.com/yyhoworks/netgate/internal/store"
	"github.com/yyhoworks/netgate/internal/updater"
)

const APILevel = 1

type ServerOptions struct {
	Version      string
	Store        *store.Store
	Caddy        *caddy.Manager
	Ddns         *ddns.Manager
	Pipeline     *pipeline.Processor
	Backups      *updater.BackupManager
	Engines      *updater.EngineManager
	CaddyDataDir string
	StaticFS     fs.FS
}

type Server struct {
	version      string
	store        *store.Store
	caddy        *caddy.Manager
	ddns         *ddns.Manager
	pipeline     *pipeline.Processor
	backups      *updater.BackupManager
	engines      *updater.EngineManager
	caddyDataDir string
	static       fs.FS
	now          func() time.Time
	mux          *http.ServeMux
}

func NewServer(opts ServerOptions) *Server {
	s := &Server{
		version:      opts.Version,
		store:        opts.Store,
		caddy:        opts.Caddy,
		ddns:         opts.Ddns,
		pipeline:     opts.Pipeline,
		backups:      opts.Backups,
		engines:      opts.Engines,
		caddyDataDir: opts.CaddyDataDir,
		static:       opts.StaticFS,
		now:          time.Now,
		mux:          http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) StartExpiryWatcher(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.sweepExpiredTempRules()
		}
	}
}

func (s *Server) sweepExpiredTempRules() {
	now := s.now()
	expired, err := s.store.ExpireTempProxies(now)
	if err != nil || len(expired) == 0 {
		return
	}
	start := time.Now()
	proxies, err := s.store.ListProxies(now)
	if err != nil {
		log.Printf("expire sweep list proxies: %v", err)
		return
	}
	if _, err := s.caddy.Apply(proxies, now); err != nil {
		log.Printf("expire sweep caddy apply: %v", err)
		return
	}
	_ = s.store.AppendLog(
		"PROXY",
		"info",
		"临时放行到期已自动关闭："+strings.Join(expired, "、"),
		int(time.Since(start).Milliseconds()),
		now,
	)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/overview", s.handleOverview)
	s.mux.HandleFunc("GET /api/v1/proxies", s.handleListProxies)
	s.mux.HandleFunc("POST /api/v1/proxies", s.handleCreateProxy)
	s.mux.HandleFunc("PATCH /api/v1/proxies/{id}", s.handleUpdateProxy)
	s.mux.HandleFunc("DELETE /api/v1/proxies/{id}", s.handleDeleteProxy)
	s.mux.HandleFunc("POST /api/v1/proxies/{id}/temp-open", s.handleTempOpenProxy)
	s.mux.HandleFunc("GET /api/v1/caddy/preview", s.handleCaddyPreview)
	s.mux.HandleFunc("GET /api/v1/tunnels", s.handleListTunnels)
	s.mux.HandleFunc("PATCH /api/v1/tunnels/{id}", s.handleUpdateTunnel)
	s.mux.HandleFunc("POST /api/v1/tunnels/hook", s.handleTunnelHook)
	s.mux.HandleFunc("GET /api/v1/ddns/records", s.handleListDdnsRecords)
	s.mux.HandleFunc("POST /api/v1/ddns/sync", s.handleDdnsSync)
	s.mux.HandleFunc("GET /api/v1/ddns/preview", s.handleDdnsPreview)
	s.mux.HandleFunc("GET /api/v1/certs", s.handleCertStatus)
	s.mux.HandleFunc("POST /api/v1/certs/renew", s.handleCertRenew)
	s.mux.HandleFunc("GET /api/v1/engines", s.handleListEngines)
	s.mux.HandleFunc("POST /api/v1/engines/{name}/check", s.handleCheckEngine)
	s.mux.HandleFunc("GET /api/v1/backups", s.handleListBackups)
	s.mux.HandleFunc("POST /api/v1/backups", s.handleCreateBackup)
	s.mux.HandleFunc("POST /api/v1/backups/{id}/restore", s.handleRestoreBackup)
	s.mux.HandleFunc("GET /api/v1/settings", s.handleGetSettings)
	s.mux.HandleFunc("PUT /api/v1/settings", s.handlePutSettings)

	if s.static != nil {
		s.mux.Handle("/", http.FileServer(http.FS(s.static)))
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(dst)
}

func mapStoreErr(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	writeErr(w, http.StatusBadRequest, err.Error())
}

func runtimeMemoryMB() int {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	mb := int(m.Sys / (1024 * 1024))
	if mb < 1 {
		return 1
	}
	return mb
}
