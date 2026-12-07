package updater

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yyhoworks/netgate/internal/store"
)

const maxBackupRetention = 20

var safeBackupIDRe = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

type BackupSnapshot struct {
	ID        string `json:"id"`
	Version   string `json:"version"`
	CreatedAt string `json:"createdAt"`
	Note      string `json:"note"`
	SizeBytes int64  `json:"sizeBytes"`
	FileCount int    `json:"fileCount"`
}

type BackupManager struct {
	mu        sync.Mutex
	backupDir string
	genDir    string
	version   string
	store     *store.Store
	now       func() time.Time
}

func NewBackupManager(backupDir, genDir, version string, st *store.Store) *BackupManager {
	return &BackupManager{
		backupDir: backupDir,
		genDir:    genDir,
		version:   version,
		store:     st,
		now:       time.Now,
	}
}

func (m *BackupManager) Create(note string) (BackupSnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.createLocked(note, true)
}

func (m *BackupManager) createLocked(note string, pruneAfter bool) (BackupSnapshot, error) {
	now := m.now()
	note = strings.TrimSpace(note)
	if note == "" {
		note = "手动快照"
	}
	id := fmt.Sprintf("v%s-%s", strings.TrimPrefix(m.version, "v"), now.Format("20060102-150405.000"))
	snapDir := filepath.Join(m.backupDir, id)
	if err := os.MkdirAll(snapDir, 0o755); err != nil {
		return BackupSnapshot{}, err
	}

	dbDst := filepath.Join(snapDir, "netgate.db")
	if err := m.store.BackupTo(dbDst); err != nil {
		_ = os.RemoveAll(snapDir)
		return BackupSnapshot{}, err
	}

	fileCount := 1
	var totalBytes int64
	if st, err := os.Stat(dbDst); err == nil {
		totalBytes += st.Size()
	}

	for _, name := range []string{"Caddyfile", "ddns-go.yaml"} {
		src := filepath.Join(m.genDir, name)
		if b, err := os.ReadFile(src); err == nil {
			dst := filepath.Join(snapDir, name)
			if err := os.WriteFile(dst, b, 0o600); err == nil {
				fileCount++
				totalBytes += int64(len(b))
			}
		}
	}

	meta := BackupSnapshot{
		ID:        id,
		Version:   m.version,
		CreatedAt: now.Format(time.RFC3339),
		Note:      note,
		SizeBytes: totalBytes,
		FileCount: fileCount,
	}
	metaBytes, _ := json.MarshalIndent(meta, "", "  ")
	if err := os.WriteFile(filepath.Join(snapDir, "meta.json"), metaBytes, 0o644); err != nil {
		_ = os.RemoveAll(snapDir)
		return BackupSnapshot{}, err
	}

	if pruneAfter {
		m.pruneLocked()
	}
	return meta, nil
}

func (m *BackupManager) List() ([]BackupSnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.listLocked()
}

func (m *BackupManager) listLocked() ([]BackupSnapshot, error) {
	entries, err := os.ReadDir(m.backupDir)
	if errors.Is(err, os.ErrNotExist) {
		return []BackupSnapshot{}, nil
	}
	if err != nil {
		return nil, err
	}

	out := make([]BackupSnapshot, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(m.backupDir, e.Name(), "meta.json"))
		if err != nil {
			continue
		}
		var snap BackupSnapshot
		if json.Unmarshal(raw, &snap) == nil && snap.ID != "" {
			out = append(out, snap)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

func (m *BackupManager) Restore(id string) (BackupSnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !safeBackupIDRe.MatchString(id) || strings.Contains(id, "..") {
		return BackupSnapshot{}, errors.New("invalid backup snapshot id")
	}
	snapDir := filepath.Join(m.backupDir, id)
	srcDB := filepath.Join(snapDir, "netgate.db")
	if _, err := os.Stat(srcDB); err != nil {
		return BackupSnapshot{}, store.ErrNotFound
	}

	// Automatic safety snapshot before restoring (defer pruning until restore completes!)
	safety, err := m.createLocked("自动回滚前备份 ("+id+")", false)
	if err != nil {
		return BackupSnapshot{}, fmt.Errorf("create safety snapshot: %w", err)
	}
	if err := m.store.RestoreFrom(srcDB); err != nil {
		return BackupSnapshot{}, err
	}
	m.pruneLocked()
	return safety, nil
}

func (m *BackupManager) pruneLocked() {
	list, err := m.listLocked()
	if err != nil || len(list) <= maxBackupRetention {
		return
	}
	for _, old := range list[maxBackupRetention:] {
		_ = os.RemoveAll(filepath.Join(m.backupDir, old.ID))
	}
}
