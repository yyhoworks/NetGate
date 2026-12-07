package store

import (
	"encoding/json"
	"strings"
)

// ClearAllProxyAndTunnelRules wipes demo/existing rules before a clean migration import.
func (s *Store) ClearAllProxyAndTunnelRules() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM proxy_rules`); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`DELETE FROM tunnel_rules`); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// CreateTunnelIfMissing inserts a STUN tunnel rule idempotently by ID or (protocol, lan_port).
func (s *Store) CreateTunnelIfMissing(t TunnelRule) (bool, error) {
	var exists int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM tunnel_rules WHERE id = ? OR (protocol = ? AND lan_port = ?)`,
		t.ID, t.Protocol, t.LanPort,
	).Scan(&exists)
	if err != nil {
		return false, err
	}
	if exists > 0 {
		return false, nil
	}
	if t.SyncTargets == nil {
		t.SyncTargets = []string{"CF TXT", "TG"}
	}
	b, _ := json.Marshal(t.SyncTargets)
	_, err = s.db.Exec(`
		INSERT INTO tunnel_rules (id, name, protocol, lan_port, public_ip, public_port, forward_target, enabled, sync_targets_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, strings.TrimSpace(t.Name), t.Protocol, t.LanPort, t.PublicIP, t.PublicPort,
		strings.TrimSpace(t.ForwardTarget), boolToInt(t.Enabled), string(b),
	)
	return err == nil, err
}
