package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

func (s *Store) GetTunnel(id string) (TunnelRule, error) {
	var t TunnelRule
	var en int
	var syncJSON string
	err := s.db.QueryRow(`
		SELECT id, name, protocol, lan_port, public_ip, public_port, forward_target, enabled, sync_targets_json
		FROM tunnel_rules WHERE id = ?`, id).
		Scan(&t.ID, &t.Name, &t.Protocol, &t.LanPort, &t.PublicIP, &t.PublicPort, &t.ForwardTarget, &en, &syncJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return TunnelRule{}, ErrNotFound
	}
	if err != nil {
		return TunnelRule{}, err
	}
	t.Enabled = en != 0
	_ = json.Unmarshal([]byte(syncJSON), &t.SyncTargets)
	if t.SyncTargets == nil {
		t.SyncTargets = []string{}
	}
	return t, nil
}

func (s *Store) SetTunnelEnabled(id string, enabled bool) (TunnelRule, error) {
	if _, err := s.GetTunnel(id); err != nil {
		return TunnelRule{}, err
	}
	if _, err := s.db.Exec(`UPDATE tunnel_rules SET enabled = ? WHERE id = ?`, boolToInt(enabled), id); err != nil {
		return TunnelRule{}, err
	}
	return s.GetTunnel(id)
}

// UpdateTunnelPublicEndpoint updates the observed STUN public IP/port without mutating
// administrative enablement, and reports whether the endpoint changed.
func (s *Store) UpdateTunnelPublicEndpoint(id, publicIP string, publicPort int) (TunnelRule, bool, error) {
	cur, err := s.GetTunnel(id)
	if err != nil {
		return TunnelRule{}, false, err
	}
	publicIP = strings.TrimSpace(publicIP)
	if cur.PublicIP == publicIP && cur.PublicPort == publicPort {
		return cur, false, nil
	}
	if _, err := s.db.Exec(`UPDATE tunnel_rules SET public_ip = ?, public_port = ? WHERE id = ?`, publicIP, publicPort, id); err != nil {
		return TunnelRule{}, false, err
	}
	updated, err := s.GetTunnel(id)
	return updated, true, err
}
