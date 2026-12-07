package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyhoworks/netgate/internal/caddy"
	"github.com/yyhoworks/netgate/internal/ddns"
	"github.com/yyhoworks/netgate/internal/pipeline"
	"github.com/yyhoworks/netgate/internal/store"
	"github.com/yyhoworks/netgate/internal/updater"
)

func TestAPIEndpointsAndPhase1BOperations(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "netgate.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	if err := st.SeedDemoIfEmpty(time.Now()); err != nil {
		t.Fatalf("seed: %v", err)
	}

	genDir := filepath.Join(dir, "gen")
	backupDir := filepath.Join(dir, "backup")
	cm := caddy.NewManager(genDir, "", "example.com", false)
	dm := ddns.NewManager(genDir, ddns.Config{NetInterface: "eth0"})
	proc := pipeline.NewProcessor(st, nil, "example.com")
	bm := updater.NewBackupManager(backupDir, genDir, "0.3.0-test", st)
	em := updater.NewEngineManager(updater.EnginePaths{}, backupDir)

	srv := NewServer(ServerOptions{
		Version:      "0.3.0-test",
		Store:        st,
		Caddy:        cm,
		Ddns:         dm,
		Pipeline:     proc,
		Backups:      bm,
		Engines:      em,
		CaddyDataDir: filepath.Join(dir, "caddy"),
	})

	// 1. Overview
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/overview", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("overview status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 2. Temp-open PVE for 30m -> preview includes pve.example.com
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/proxies/pve/temp-open", bytes.NewBufferString(`{"minutes":30}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("temp-open status=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/caddy/preview", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "pve.example.com") {
		t.Fatalf("expected pve.example.com in preview, got %d %s", rec.Code, rec.Body.String())
	}

	// 3. Natter Tunnel Hook -> idempotent update & dedup
	hookBody := `{"tunnelId":"web","protocol":"TCP","publicIp":"198.51.100.42","publicPort":45123}`
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/tunnels/hook", bytes.NewBufferString(hookBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("tunnel hook failed: %d %s", rec.Code, rec.Body.String())
	}
	var hookRes pipeline.HookResult
	if err := json.Unmarshal(rec.Body.Bytes(), &hookRes); err != nil || !hookRes.Changed {
		t.Fatalf("expected changed=true, got %+v", hookRes)
	}
	// Duplicate call -> changed=false
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/tunnels/hook", bytes.NewBufferString(hookBody)))
	_ = json.Unmarshal(rec.Body.Bytes(), &hookRes)
	if hookRes.Changed {
		t.Fatalf("expected idempotent dedup changed=false, got %+v", hookRes)
	}

	// 4. DDNS sync + preview & Cert renew
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/ddns/sync", bytes.NewBufferString(`{"mode":"sync"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("ddns sync failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/ddns/preview", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ddns-go.yaml") {
		t.Fatalf("ddns preview failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/certs/renew", bytes.NewBufferString(`{"force":false}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("cert renew failed: %d %s", rec.Code, rec.Body.String())
	}

	// 5. Phase 1C Backups create/list/restore & Engines inspect/check
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/backups", bytes.NewBufferString(`{"note":"smoke"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create backup failed: %d %s", rec.Code, rec.Body.String())
	}
	var snap updater.BackupSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil || snap.ID == "" {
		t.Fatalf("invalid snapshot: %+v", snap)
	}
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/backups/"+snap.ID+"/restore", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("restore backup failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/engines", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"caddy"`) {
		t.Fatalf("engines list failed: %d %s", rec.Code, rec.Body.String())
	}

	// 6. Auth middleware enforcement when tokens are configured
	secured := NewServer(ServerOptions{
		Version:    "0.3.0-test",
		ZoneName:   "example.com",
		AdminToken: "secret-admin",
		HookToken:  "secret-hook",
		Store:      st,
		Caddy:      cm,
		Ddns:       dm,
		Pipeline:   proc,
	})
	rec = httptest.NewRecorder()
	secured.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/overview", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without admin token, got %d", rec.Code)
	}
	reqAuth := httptest.NewRequest(http.MethodGet, "/api/v1/overview", nil)
	reqAuth.Header.Set("Authorization", "Bearer secret-admin")
	rec = httptest.NewRecorder()
	secured.Handler().ServeHTTP(rec, reqAuth)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid bearer token, got %d", rec.Code)
	}
}
