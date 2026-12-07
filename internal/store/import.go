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
		t.SyncTargets = deriveSyncTargets(t.DnsARecords, t.DnsTxtRecords, t.WebhookEnabled, t.TelegramEnabled)
	}
	stun := strings.TrimSpace(t.StunServer)
	if stun == "" {
		stun = "stun.miwifi.com"
	}
	sb, _ := json.Marshal(t.SyncTargets)
	ab, _ := json.Marshal(cleanStringList(t.DnsARecords, true))
	tb, _ := json.Marshal(cleanStringList(t.DnsTxtRecords, true))
	_, err = s.db.Exec(`
		INSERT INTO tunnel_rules (id, name, protocol, lan_port, public_ip, public_port, forward_target, enabled, sync_targets_json, stun_server, dns_a_json, dns_txt_json, webhook_enabled, telegram_enabled, notify_template)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, strings.TrimSpace(t.Name), t.Protocol, t.LanPort, t.PublicIP, t.PublicPort,
		strings.TrimSpace(t.ForwardTarget), boolToInt(t.Enabled), string(sb), stun,
		string(ab), string(tb), boolToInt(t.WebhookEnabled), boolToInt(t.TelegramEnabled), strings.TrimSpace(t.NotifyTemplate),
	)
	return err == nil, err
}
