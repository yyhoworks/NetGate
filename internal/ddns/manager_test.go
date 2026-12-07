package ddns

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDdnsApplyAndMaskedPreview(t *testing.T) {
	genDir := filepath.Join(t.TempDir(), "gen")
	mgr := NewManager(genDir, Config{
		NetInterface: "eth0",
		Domains:      []string{"*.example.com", "*.ipv6.example.com"},
		CFToken:      "demo-secret-token-value",
	})

	if err := mgr.Apply(); err != nil {
		t.Fatalf("apply ddns-go.yaml failed: %v", err)
	}
	raw, err := os.ReadFile(mgr.GeneratedPath())
	if err != nil {
		t.Fatalf("read generated yaml: %v", err)
	}
	if !strings.Contains(string(raw), "netinterface: eth0") || !strings.Contains(string(raw), "enable: false") {
		t.Fatalf("unexpected generated yaml:\n%s", string(raw))
	}

	preview := mgr.PreviewYAML()
	if strings.Contains(preview, "demo-secret-token-value") {
		t.Fatalf("preview must mask CF token, got:\n%s", preview)
	}
	if !strings.Contains(preview, "********") {
		t.Fatalf("expected masked marker in preview:\n%s", preview)
	}
}
