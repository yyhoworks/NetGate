package updater

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicReplaceBinaryChecksumAndRollback(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "bin", "caddy")
	cand := filepath.Join(dir, "caddy.cand")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(target, []byte("OLD_BINARY_V1"), 0o755)
	_ = os.WriteFile(cand, []byte("NEW_BINARY_V2"), 0o755)

	em := NewEngineManager(EnginePaths{}, filepath.Join(dir, "backup"))

	// 1. Bad SHA256 -> rejected, target untouched
	if err := em.AtomicReplaceBinary(target, cand, "deadbeef", nil); err == nil {
		t.Fatal("expected sha256 mismatch to fail")
	}
	got, _ := os.ReadFile(target)
	if string(got) != "OLD_BINARY_V1" {
		t.Fatalf("target modified on bad checksum: %s", string(got))
	}

	// 2. Valid SHA256 but verifyFn fails -> rolled back to OLD_BINARY_V1
	sha, err := ComputeFileSHA256(cand)
	if err != nil {
		t.Fatal(err)
	}
	if err := em.AtomicReplaceBinary(target, cand, sha, func(string) error { return errors.New("smoke failed") }); err == nil {
		t.Fatal("expected verify failure to return error")
	}
	got, _ = os.ReadFile(target)
	if string(got) != "OLD_BINARY_V1" {
		t.Fatalf("expected rollback to OLD_BINARY_V1, got %s", string(got))
	}

	// 3. Valid SHA256 + passing verifyFn -> replaced cleanly
	if err := em.AtomicReplaceBinary(target, cand, sha, func(string) error { return nil }); err != nil {
		t.Fatalf("expected clean atomic upgrade, err=%v", err)
	}
	got, _ = os.ReadFile(target)
	if string(got) != "NEW_BINARY_V2" {
		t.Fatalf("expected NEW_BINARY_V2, got %s", string(got))
	}
}
