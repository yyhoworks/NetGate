package updater

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/yyhoworks/netgate/internal/store"
)

func TestBackupCreateAndTransactionalRestore(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "netgate.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	if err := st.SeedDemoIfEmpty(time.Now()); err != nil {
		t.Fatalf("seed: %v", err)
	}

	bm := NewBackupManager(filepath.Join(dir, "backup"), filepath.Join(dir, "gen"), "0.2.0-test", st)
	snap, err := bm.Create("升级前快照")
	if err != nil {
		t.Fatalf("create backup: %v", err)
	}
	if snap.FileCount < 1 || snap.SizeBytes <= 0 {
		t.Fatalf("unexpected snapshot metadata: %+v", snap)
	}

	// Mutate setting after backup
	_, err = st.SaveSettings(store.Settings{
		IkuaiEndpoint: "http://192.168.1.99", WebhookURL: "https://hook.example.test/changed",
		TelegramProxyURL: "http://192.168.1.3:7890", DdnsIntervalSec: 120,
	})
	if err != nil {
		t.Fatalf("mutate settings: %v", err)
	}

	// Restore snapshot -> verify original settings return AND pre-restore safety backup created
	time.Sleep(5 * time.Millisecond)
	if _, err := bm.Restore(snap.ID); err != nil {
		t.Fatalf("restore backup: %v", err)
	}

	got, err := st.GetSettings()
	if err != nil || got.IkuaiEndpoint != "http://192.168.1.1" || got.DdnsIntervalSec != 300 {
		t.Fatalf("expected original settings restored, got %+v err=%v", got, err)
	}

	list, err := bm.List()
	if err != nil || len(list) != 2 {
		t.Fatalf("expected 2 snapshots (original + safety), got %d err=%v", len(list), err)
	}

	// Reject path traversal
	if _, err := bm.Restore("../etc"); err == nil {
		t.Fatal("expected traversal id to fail")
	}
}
