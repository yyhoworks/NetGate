package caddy

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/yyhoworks/netgate/internal/store"
)

type Manager struct {
	mu            sync.Mutex
	genDir        string
	caddyBin      string
	reloadEnabled bool
	opts          RenderOptions
}

func NewManager(genDir, caddyBin, zoneName string, reloadEnabled bool) *Manager {
	return &Manager{
		genDir:        genDir,
		caddyBin:      caddyBin,
		reloadEnabled: reloadEnabled,
		opts:          DefaultRenderOptions(zoneName),
	}
}

func (m *Manager) GeneratedPath() string {
	return filepath.Join(m.genDir, "Caddyfile")
}

func (m *Manager) SetZone(zoneName string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.opts = DefaultRenderOptions(zoneName)
}

func (m *Manager) UpdateOptions(opts RenderOptions) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(opts.WildcardHosts) > 0 {
		m.opts.WildcardHosts = opts.WildcardHosts
	}
	if len(opts.Ports) > 0 {
		m.opts.Ports = opts.Ports
	}
	m.opts.AcmeEmail = strings.TrimSpace(opts.AcmeEmail)
}

func (m *Manager) Preview(proxies []store.ProxyRule, now time.Time) (string, int, error) {
	m.mu.Lock()
	opts := m.opts
	m.mu.Unlock()
	return RenderCaddyfile(proxies, now, opts)
}

// Apply renders data/gen/Caddyfile.tmp, validates via caddy if installed,
// atomically swaps the file, and optionally triggers caddy reload.
func (m *Manager) Apply(proxies []store.ProxyRule, now time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	content, active, err := RenderCaddyfile(proxies, now, m.opts)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(m.genDir, 0o755); err != nil {
		return 0, fmt.Errorf("create gen dir: %w", err)
	}

	dst := m.GeneratedPath()
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		return 0, fmt.Errorf("write temp Caddyfile: %w", err)
	}

	hasBin := m.caddyBin != "" && fileExists(m.caddyBin)
	if hasBin {
		cmd := exec.Command(m.caddyBin, "validate", "--config", tmp, "--adapter", "caddyfile")
		if os.Getenv("CF_API_TOKEN") == "" {
			cmd.Env = append(os.Environ(), "CF_API_TOKEN="+strings.Repeat("0", 40))
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			_ = os.Remove(tmp)
			return 0, fmt.Errorf("caddy validate failed: %s: %w", string(out), err)
		}
	}

	var prevBytes []byte
	hadPrev := false
	if b, err := os.ReadFile(dst); err == nil {
		prevBytes = b
		hadPrev = true
	}

	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return 0, fmt.Errorf("atomic swap Caddyfile: %w", err)
	}

	if hasBin && m.reloadEnabled {
		cmd := exec.Command(m.caddyBin, "reload", "--config", dst, "--adapter", "caddyfile")
		if out, err := cmd.CombinedOutput(); err != nil {
			if hadPrev {
				_ = os.WriteFile(dst, prevBytes, 0o644)
			}
			return 0, fmt.Errorf("caddy reload failed (rolled back): %s: %w", string(out), err)
		}
	}
	return active, nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
