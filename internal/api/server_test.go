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
	"github.com/yyhoworks/netgate/internal/store"
)

func TestAPIEndpointsAndCaddySync(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "netgate.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	if err := st.SeedDemoIfEmpty(time.Now()); err != nil {
		t.Fatalf("seed: %v", err)
	}

	cm := caddy.NewManager(filepath.Join(dir, "gen"), "", false)
	srv := NewServer("0.1.0-test", st, cm, nil)

	// 1. Overview
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/overview", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("overview status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 2. Temp-open PVE for 30m
	body := bytes.NewBufferString(`{"minutes":30}`)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/proxies/pve/temp-open", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("temp-open status=%d body=%s", rec.Code, rec.Body.String())
	}
	var pve store.ProxyRule
	if err := json.Unmarshal(rec.Body.Bytes(), &pve); err != nil || pve.TempRemainingSec <= 0 {
		t.Fatalf("expected tempRemainingSec > 0, got %+v", pve)
	}

	// 3. Preview Caddyfile includes temporary pve.example.com
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/caddy/preview", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "pve.example.com") {
		t.Fatalf("expected pve.example.com in preview, got %d %s", rec.Code, rec.Body.String())
	}

	// 4. Save settings
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/settings", bytes.NewBufferString(`{"ikuaiEndpoint":"http://192.168.1.1","webhookUrl":"https://hook.example.test/ok","telegramProxyUrl":"http://192.168.1.3:7890","ddnsIntervalSec":180}`))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ddnsIntervalSec":180`) {
		t.Fatalf("settings update failed: %d %s", rec.Code, rec.Body.String())
	}
}
