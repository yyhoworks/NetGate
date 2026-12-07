package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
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
	mu        sync.Mutex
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
		st.Running = isServiceActive(ctx, name)
	}
	return st
}

func isServiceActive(ctx context.Context, name string) bool {
	svc := name
	if name == "natter" {
		svc = "natter-web"
	}
	cctx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()
	if _, err := exec.LookPath("rc-service"); err == nil {
		return exec.CommandContext(cctx, "rc-service", svc, "status").Run() == nil
	}
	return false
}

// AtomicReplaceBinary streams SHA-256 verification and file copy to keep memory low,
// backs up the previous binary explicitly, atomically installs the candidate,
// and restores via atomic rename if verifyFn fails.
func (m *EngineManager) AtomicReplaceBinary(targetPath, candidatePath, expectedSHA256 string, verifyFn func(path string) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	actualHex, err := ComputeFileSHA256(candidatePath)
	if err != nil {
		return err
	}
	if expectedSHA256 != "" && !strings.EqualFold(actualHex, strings.TrimSpace(expectedSHA256)) {
		return fmt.Errorf("sha256 mismatch: expected %s got %s", expectedSHA256, actualHex)
	}

	targetDir := filepath.Dir(targetPath)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(m.backupDir, 0o755); err != nil {
		return err
	}

	var rollbackStage string
	if _, err := os.Stat(targetPath); err == nil {
		bakName := fmt.Sprintf("bin-%s-%s", filepath.Base(targetPath), time.Now().Format("20060102-150405.000"))
		bakPath := filepath.Join(m.backupDir, bakName)
		if err := copyFileStream(targetPath, bakPath, 0o755); err != nil {
			return fmt.Errorf("backup previous binary: %w", err)
		}
		rollbackStage = targetPath + ".rollback-" + fmt.Sprintf("%d", time.Now().UnixNano())
		if err := copyFileStream(targetPath, rollbackStage, 0o755); err != nil {
			return fmt.Errorf("stage rollback binary: %w", err)
		}
		defer func() { _ = os.Remove(rollbackStage) }()
	}

	stagingPath := fmt.Sprintf("%s.new-%d", targetPath, time.Now().UnixNano())
	if err := copyFileStream(candidatePath, stagingPath, 0o755); err != nil {
		_ = os.Remove(stagingPath)
		return fmt.Errorf("stage candidate binary: %w", err)
	}
	if err := os.Rename(stagingPath, targetPath); err != nil {
		_ = os.Remove(stagingPath)
		return fmt.Errorf("atomic rename binary: %w", err)
	}

	if verifyFn != nil {
		if err := verifyFn(targetPath); err != nil {
			if rollbackStage != "" {
				if rbErr := os.Rename(rollbackStage, targetPath); rbErr != nil {
					return fmt.Errorf("verify failed (%v) AND rollback rename failed (%v)", err, rbErr)
				}
			} else {
				_ = os.Remove(targetPath)
			}
			return fmt.Errorf("post-upgrade verify failed (rolled back): %w", err)
		}
	}
	return nil
}

func ComputeFileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open file for sha256: %w", err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("hash file: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func copyFileStream(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
