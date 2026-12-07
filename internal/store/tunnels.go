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

func (s *Store) CreateTunnel(in TunnelRuleInput) (TunnelRule, error) {
	name := strings.TrimSpace(in.Name)
	target := strings.TrimSpace(in.ForwardTarget)
	proto := strings.ToUpper(strings.TrimSpace(in.Protocol))
	if name == "" || target == "" || in.LanPort < 1 || in.LanPort > 65535 {
		return TunnelRule{}, errors.New("name, lanPort (1-65535), and forwardTarget are required")
	}
	if proto != "TCP" && proto != "UDP" {
		proto = "TCP"
	}
	enabled := false
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	syncTargets := in.SyncTargets
	if len(syncTargets) == 0 {
		syncTargets = []string{"CF TXT", "TG"}
	}
	b, _ := json.Marshal(syncTargets)
	id := newID("tn")
	_, err := s.db.Exec(`
		INSERT INTO tunnel_rules (id, name, protocol, lan_port, public_ip, public_port, forward_target, enabled, sync_targets_json)
		VALUES (?, ?, ?, ?, '', 0, ?, ?, ?)`,
		id, name, proto, in.LanPort, target, boolToInt(enabled), string(b))
	if err != nil {
		return TunnelRule{}, err
	}
	return s.GetTunnel(id)
}

func (s *Store) DeleteTunnel(id string) error {
	res, err := s.db.Exec(`DELETE FROM tunnel_rules WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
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
