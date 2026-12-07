package caddy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yyhoworks/netgate/internal/store"
)

func TestRenderAndApplyCaddyfile(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	proxies := []store.ProxyRule{
		{ID: "emby", Name: "Emby", Host: "emby.example.org", Target: "http://192.168.1.10:8096", Enabled: true, Websocket: true},
		{ID: "pve", Name: "PVE", Host: "pve.example.org", Target: "https://192.168.1.20:8006", Enabled: false, TempUntil: now.Add(30 * time.Minute).Unix(), TLSInsecureSkipVerify: true},
		{ID: "off", Name: "Off", Host: "off.example.org", Target: "http://192.168.1.10:9999", Enabled: false},
	}

	genDir := filepath.Join(t.TempDir(), "gen")
	mgr := NewManager(genDir, "", "example.org", false)
	active, err := mgr.Apply(proxies, now)
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if active != 2 {
		t.Fatalf("expected 2 active rules, got %d", active)
	}

	raw, err := os.ReadFile(mgr.GeneratedPath())
	if err != nil {
		t.Fatalf("read generated Caddyfile: %v", err)
	}
	text := string(raw)
	for _, want := range []string{"*.example.org:443, *.example.org:6888, *.ipv6.example.org:443, *.ipv6.example.org:6888", "emby.example.org", "flush_interval -1", "pve.example.org", "tls_insecure_skip_verify"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in rendered Caddyfile:\n%s", want, text)
		}
	}
	if strings.Contains(text, "off.example.org") {
		t.Fatalf("disabled rule should not be rendered:\n%s", text)
	}
}

func TestRenderRejectsUnsafeInjectionIncludingMultilineName(t *testing.T) {
	now := time.Now()
	_, _, err := RenderCaddyfile([]store.ProxyRule{
		{ID: "bad", Name: "Bad", Host: "a.example.com {\nrespond 200", Target: "http://192.168.1.10:80", Enabled: true},
	}, now, DefaultRenderOptions("example.com"))
	if err == nil {
		t.Fatal("expected injection host to fail validation")
	}

	_, _, err = RenderCaddyfile([]store.ProxyRule{
		{ID: "bad2", Name: "PVE\nrespond 200", Host: "pve.example.com", Target: "https://192.168.1.20:8006", Enabled: false, TempUntil: now.Add(5 * time.Minute).Unix()},
	}, now, DefaultRenderOptions("example.com"))
	if err == nil {
		t.Fatal("expected multiline proxy name to be rejected")
	}
}
