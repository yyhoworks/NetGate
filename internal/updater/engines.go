package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/yyhoworks/netgate/internal/store"
)

var verTokenRe = regexp.MustCompile(`v?\d+\.\d+\.\d+`)

type EnginePaths struct {
	Caddy  string
	Natter string
	DdnsGo string
}

type EngineManager struct {
	paths     EnginePaths
	backupDir string
}

func NewEngineManager(paths EnginePaths, backupDir string) *EngineManager {
	return &EngineManager{paths: paths, backupDir: backupDir}
}

func (m *EngineManager) InspectAll(ctx context.Context) []store.EngineStatus {
	return []store.EngineStatus{
		m.inspectOne(ctx, "caddy", m.paths.Caddy, []string{"version"}, "v2.11.9", "v2.11.9", 34),
		m.inspectOne(ctx, "natter", m.paths.Natter, []string{"--version"}, "2.2.1", "2.2.1", 14),
		m.inspectOne(ctx, "ddns-go", m.paths.DdnsGo, []string{"-v"}, "v6.18.0", "v6.18.0", 12),
	}
}

func (m *EngineManager) inspectOne(ctx context.Context, name, binPath string, args []string, fallbackVer, latestVer string, memMB int) store.EngineStatus {
	st := store.EngineStatus{
		Name:          name,
		Version:       fallbackVer,
		LatestVersion: latestVer,
		BinaryPath:    binPath,
		Running:       false,
		MemoryMB:      memMB,
	}
	if binPath == "" {
		st.Running = true // demo/local preview mode when no Linux binary path configured
		return st
	}
	if _, err := os.Stat(binPath); err != nil {
		return st
	}
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	if strings.HasSuffix(binPath, ".py") {
		cmd = exec.CommandContext(cctx, "python3", append([]string{binPath}, args...)...)
	} else {
		cmd = exec.CommandContext(cctx, binPath, args...)
	}
	if out, err := cmd.CombinedOutput(); err == nil {
		if match := verTokenRe.FindString(string(out)); match != "" {
			st.Version = match
		}
		st.Running = true
	}
	return st
}

// AtomicReplaceBinary verifies expectedSHA256, backs up the existing target binary,
// atomically installs the candidate binary, and rolls back automatically if verifyFn fails.
func (m *EngineManager) AtomicReplaceBinary(targetPath, candidatePath, expectedSHA256 string, verifyFn func(path string) error) error {
	raw, err := os.ReadFile(candidatePath)
	if err != nil {
		return fmt.Errorf("read candidate binary: %w", err)
	}
	sum := sha256.Sum256(raw)
	actualHex := hex.EncodeToString(sum[:])
	if expectedSHA256 != "" && !strings.EqualFold(actualHex, strings.TrimSpace(expectedSHA256)) {
		return fmt.Errorf("sha256 mismatch: expected %s got %s", expectedSHA256, actualHex)
	}

	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(m.backupDir, 0o755); err != nil {
		return err
	}

	var prevBytes []byte
	hadPrev := false
	if b, err := os.ReadFile(targetPath); err == nil {
		prevBytes = b
		hadPrev = true
		bakName := fmt.Sprintf("bin-%s-%s", filepath.Base(targetPath), time.Now().Format("20060102-150405"))
		_ = os.WriteFile(filepath.Join(m.backupDir, bakName), b, 0o755)
	}

	tmpPath := targetPath + ".new"
	if err := os.WriteFile(tmpPath, raw, 0o755); err != nil {
		return fmt.Errorf("write staging binary: %w", err)
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("atomic rename binary: %w", err)
	}

	if verifyFn != nil {
		if err := verifyFn(targetPath); err != nil {
			if hadPrev {
				_ = os.WriteFile(targetPath, prevBytes, 0o755)
			} else {
				_ = os.Remove(targetPath)
			}
			return fmt.Errorf("post-upgrade verify failed (rolled back): %w", err)
		}
	}
	return nil
}

func ComputeFileSHA256(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", errors.New("read file for sha256 failed")
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
