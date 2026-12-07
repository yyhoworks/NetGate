package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStoreProxyLifecycleAndTempExpiry(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "netgate.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer s.Close()

	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	if err := s.SeedDemoIfEmpty(now); err != nil {
		t.Fatalf("seed: %v", err)
	}

	list, err := s.ListProxies(now)
	if err != nil || len(list) != 14 {
		t.Fatalf("expected 14 seeded proxies, got %d (err=%v)", len(list), err)
	}

	// Temp open admin rule for 30 minutes
	pve, err := s.SetProxyTempOpen("pve", 30, now)
	if err != nil {
		t.Fatalf("temp open pve: %v", err)
	}
	if pve.TempRemainingSec != 1800 || !pve.IsActiveAt(now) {
		t.Fatalf("expected pve active for 1800s, got %+v", pve)
	}

	// Expire after 31 minutes
	expired, err := s.ExpireTempProxies(now.Add(31 * time.Minute))
	if err != nil {
		t.Fatalf("expire temp proxies: %v", err)
	}
	if len(expired) != 1 || expired[0] != "PVE 宿主机" {
		t.Fatalf("expected PVE expired, got %v", expired)
	}

	// Create, patch, delete
	created, err := s.CreateProxy(ProxyRuleInput{
		Name:   "Demo App",
		Host:   "demo.example.com",
		Target: "http://192.168.1.10:8123",
		Mode:   "always",
		Preset: "自定义",
	}, now)
	if err != nil {
		t.Fatalf("create proxy: %v", err)
	}
	off := false
	updated, err := s.UpdateProxy(created.ID, ProxyRulePatch{Enabled: &off}, now)
	if err != nil || updated.Enabled {
		t.Fatalf("expected disabled proxy, got %+v (err=%v)", updated, err)
	}
	if err := s.DeleteProxy(created.ID); err != nil {
		t.Fatalf("delete proxy: %v", err)
	}

	// Settings validation & SecretVault control-char rejection
	if _, err := s.SaveSettings(Settings{ZoneName: "bad domain {", NetInterface: "eth0", DdnsIntervalSec: 300}); err == nil {
		t.Fatal("expected invalid zoneName to be rejected")
	}
	vault := OpenSecretVault(filepath.Join(dir, "secrets.env"))
	if err := vault.SetMany(map[string]string{"CF_API_TOKEN": "bad\ntoken"}); err == nil {
		t.Fatal("expected newline in secret to be rejected")
	}
	if err := vault.SetMany(map[string]string{"CF_API_TOKEN": "demo_valid_token_value"}); err != nil {
		t.Fatalf("expected valid secret write, got %v", err)
	}
	if got := vault.Get("CF_API_TOKEN"); got != "demo_valid_token_value" {
		t.Fatalf("unexpected secret readback: %q", got)
	}
}
