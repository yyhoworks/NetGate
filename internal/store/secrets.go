package store

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// SecretVault stores write-only credentials in a 0600 env file alongside the DB
// so UI-configured secrets persist cleanly and can also be sourced by upstream engines.
type SecretVault struct {
	mu   sync.RWMutex
	path string
	vals map[string]string
}

func OpenSecretVault(envPath string) *SecretVault {
	v := &SecretVault{
		path: envPath,
		vals: map[string]string{},
	}
	v.loadFile()
	return v
}

func (v *SecretVault) Get(key string) string {
	if v != nil {
		v.mu.RLock()
		val := strings.TrimSpace(v.vals[key])
		v.mu.RUnlock()
		if val != "" {
			return val
		}
	}
	return strings.TrimSpace(os.Getenv(key))
}

func (v *SecretVault) SetMany(updates map[string]string) error {
	if v == nil || v.path == "" {
		return nil
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	changed := false
	for k, val := range updates {
		val = strings.TrimSpace(val)
		if val == "" {
			continue
		}
		if strings.ContainsAny(val, "\r\n\x00") {
			return fmt.Errorf("secret %s must not contain newlines or control characters", k)
		}
		v.vals[k] = val
		_ = os.Setenv(k, val)
		changed = true
	}
	if !changed {
		return nil
	}
	return v.saveLocked()
}

func (v *SecretVault) loadFile() {
	f, err := os.Open(v.path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if k != "" && val != "" {
			v.vals[k] = val
			if os.Getenv(k) == "" {
				_ = os.Setenv(k, val)
			}
		}
	}
}

func (v *SecretVault) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(v.path), 0o755); err != nil {
		return err
	}
	keys := make([]string, 0, len(v.vals))
	for k := range v.vals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("# Managed by NetGate WebUI (0600). Do not commit.\n")
	for _, k := range keys {
		b.WriteString(fmt.Sprintf("%s=%q\n", k, v.vals[k]))
	}
	tmp := v.path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, v.path)
}
