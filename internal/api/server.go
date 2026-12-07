package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/yyhoworks/netgate/internal/caddy"
	"github.com/yyhoworks/netgate/internal/ddns"
	"github.com/yyhoworks/netgate/internal/integration/cloudflare"
	"github.com/yyhoworks/netgate/internal/pipeline"
	"github.com/yyhoworks/netgate/internal/store"
	"github.com/yyhoworks/netgate/internal/updater"
)

const APILevel = 1

type ServerOptions struct {
	Version      string
	ZoneName     string
	AdminToken   string
	HookToken    string
	Store        *store.Store
	Secrets      *store.SecretVault
	Caddy        *caddy.Manager
	Ddns         *ddns.Manager
	Cloudflare   *cloudflare.Client
	Pipeline     *pipeline.Processor
	Backups      *updater.BackupManager
	Engines      *updater.EngineManager
	CaddyDataDir string
	StaticFS     fs.FS
}

type Server struct {
	applyMu      sync.Mutex
	version      string
	zoneName     string
	adminToken   string
	hookToken    string
	store        *store.Store
	secrets      *store.SecretVault
	caddy        *caddy.Manager
	ddns         *ddns.Manager
	cf           *cloudflare.Client
	pipeline     *pipeline.Processor
	backups      *updater.BackupManager
	engines      *updater.EngineManager
	caddyDataDir string
	static       fs.FS
	now          func() time.Time
	mux          *http.ServeMux
}

func NewServer(opts ServerOptions) *Server {
	zone := strings.TrimSpace(opts.ZoneName)
	if zone == "" {
		zone = "example.com"
	}
	s := &Server{
		version:      opts.Version,
		zoneName:     zone,
		adminToken:   strings.TrimSpace(opts.AdminToken),
		hookToken:    strings.TrimSpace(opts.HookToken),
		store:        opts.Store,
		secrets:      opts.Secrets,
		caddy:        opts.Caddy,
		ddns:         opts.Ddns,
		cf:           opts.Cloudflare,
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
	return s.authMiddleware(s.mux)
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if !strings.HasPrefix(p, "/api/v1/") || p == "/api/v1/health" {
			next.ServeHTTP(w, r)
			return
		}
		if p == "/api/v1/tunnels/hook" {
			if s.hookToken != "" && !tokenMatches(extractToken(r, "X-NetGate-Hook-Token"), s.hookToken) {
				writeErr(w, http.StatusUnauthorized, "missing or invalid hook token")
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		if s.adminToken != "" && !tokenMatches(extractToken(r, "X-NetGate-Token"), s.adminToken) {
			writeErr(w, http.StatusUnauthorized, "unauthorized: valid bearer token required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func extractToken(r *http.Request, customHeader string) string {
	if h := strings.TrimSpace(r.Header.Get(customHeader)); h != "" {
		return h
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func tokenMatches(got, expected string) bool {
	if got == "" || expected == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(expected)) == 1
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

// sweepExpiredTempRules applies Caddy FIRST before clearing DB markers so failed
// reloads keep the pending expiry work and automatically retry on the next tick.
func (s *Server) sweepExpiredTempRules() {
	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	now := s.now()
	expired, err := s.store.ListExpiredTempProxyNames(now)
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
		log.Printf("expire sweep caddy apply (will retry): %v", err)
		return
	}
	if _, err := s.store.ExpireTempProxies(now); err != nil {
		log.Printf("expire sweep clear markers: %v", err)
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
	s.mux.HandleFunc("POST /api/v1/tunnels", s.handleCreateTunnel)
	s.mux.HandleFunc("PATCH /api/v1/tunnels/{id}", s.handleUpdateTunnel)
	s.mux.HandleFunc("DELETE /api/v1/tunnels/{id}", s.handleDeleteTunnel)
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
	s.mux.HandleFunc("POST /api/v1/import/lucky/preview", s.handleLuckyPreview)
	s.mux.HandleFunc("POST /api/v1/import/lucky/apply", s.handleLuckyApply)
	s.mux.HandleFunc("GET /api/v1/settings", s.handleGetSettings)
	s.mux.HandleFunc("PUT /api/v1/settings", s.handlePutSettings)
	s.mux.HandleFunc("POST /api/v1/settings/test-cloudflare", s.handleTestCloudflare)
	s.mux.HandleFunc("POST /api/v1/settings/test-telegram", s.handleTestTelegram)
	s.mux.HandleFunc("POST /api/v1/system/clear-demo", s.handleClearDemo)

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
