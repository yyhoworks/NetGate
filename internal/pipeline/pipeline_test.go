package pipeline

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/yyhoworks/netgate/internal/store"
)

func TestPipelineIdempotentDedup(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "netgate.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	if err := st.SeedDemoIfEmpty(time.Now()); err != nil {
		t.Fatalf("seed: %v", err)
	}

	proc := NewProcessor(st, nil, "example.com")

	// First change -> changed=true
	r1, err := proc.HandleTunnelHook(context.Background(), HookInput{
		TunnelID: "wg", Protocol: "UDP", PublicIP: "198.51.100.42", PublicPort: 41234,
	})
	if err != nil || !r1.Changed || r1.PublicAddr != "198.51.100.42:41234" {
		t.Fatalf("expected changed hook result, got %+v err=%v", r1, err)
	}

	// Identical repeat -> changed=false (idempotent dedup)
	r2, err := proc.HandleTunnelHook(context.Background(), HookInput{
		TunnelID: "wg", Protocol: "UDP", PublicIP: "198.51.100.42", PublicPort: 41234,
	})
	if err != nil || r2.Changed {
		t.Fatalf("expected dedup no-op, got %+v err=%v", r2, err)
	}
}
