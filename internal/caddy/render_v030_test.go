package caddy

import (
	"strings"
	"testing"
	"time"

	"github.com/yyhoworks/netgate/internal/store"
)

func TestRenderCaddyfileMultiHostLanOnlyAndPathTarget(t *testing.T) {
	now := time.Now()
	rules := []store.ProxyRule{
		{
			ID:         "nav",
			Name:       "Navidrome",
			Host:       "music.example.com",
			ExtraHosts: []string{"music.ipv6.example.com", "music-api.example.com"},
			Target:     "http://192.168.1.10:4533",
			Mode:       "always",
			Enabled:    true,
		},
		{
			ID:      "dns",
			Name:    "LocalDNS",
			Host:    "dns.example.com",
			Target:  "http://192.168.1.7:9099",
			Mode:    "admin",
			Enabled: true,
			LanOnly: true,
		},
		{
			ID:      "sub",
			Name:    "Sub",
			Host:    "sub.example.com",
			Target:  "http://192.168.10.2/api/feed/demo",
			Mode:    "always",
			Enabled: true,
		},
	}

	opts := RenderOptions{
		AcmeEmail:     "admin@example.com",
		WildcardHosts: []string{"*.example.com", "*.ipv6.example.com", "*.ipv4.example.com"},
		Ports:         []int{443, 6888},
	}
	out, active, err := RenderCaddyfile(rules, now, opts)
	if err != nil {
		t.Fatalf("unexpected render error: %v", err)
	}
	if active != 3 {
		t.Fatalf("expected 3 active rules, got %d", active)
	}
	for _, want := range []string{
		"email admin@example.com",
		"*.ipv4.example.com:6888",
		"host music.example.com music.ipv6.example.com music-api.example.com",
		"not remote_ip private_ranges 127.0.0.1 ::1",
		"respond @denied_r2_dns \"LAN Only\" 403",
		"rewrite * /api/feed/demo",
		"reverse_proxy http://192.168.10.2",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected Caddyfile to contain %q, got:\n%s", want, out)
		}
	}
}
