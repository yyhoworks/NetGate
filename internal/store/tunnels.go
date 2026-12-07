package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

const tunnelCols = `id, name, protocol, lan_port, public_ip, public_port, forward_target, enabled, sync_targets_json, stun_server, dns_a_json, dns_txt_json, webhook_enabled, telegram_enabled, notify_template`

func scanTunnel(scan func(dest ...any) error) (TunnelRule, error) {
	var t TunnelRule
	var en, wh, tg int
	var syncJSON, dnsAJSON, dnsTxtJSON string
	err := scan(
		&t.ID, &t.Name, &t.Protocol, &t.LanPort, &t.PublicIP, &t.PublicPort,
		&t.ForwardTarget, &en, &syncJSON, &t.StunServer, &dnsAJSON, &dnsTxtJSON,
		&wh, &tg, &t.NotifyTemplate,
	)
	if err != nil {
		return TunnelRule{}, err
	}
	t.Enabled = en != 0
	t.WebhookEnabled = wh != 0
	t.TelegramEnabled = tg != 0
	if strings.TrimSpace(t.StunServer) == "" {
		t.StunServer = "stun.miwifi.com"
	}
	_ = json.Unmarshal([]byte(syncJSON), &t.SyncTargets)
	_ = json.Unmarshal([]byte(dnsAJSON), &t.DnsARecords)
	_ = json.Unmarshal([]byte(dnsTxtJSON), &t.DnsTxtRecords)
	if t.SyncTargets == nil {
		t.SyncTargets = []string{}
	}
	if t.DnsARecords == nil {
		t.DnsARecords = []string{}
	}
	if t.DnsTxtRecords == nil {
		t.DnsTxtRecords = []string{}
	}
	return t, nil
}

func (s *Store) ListTunnels() ([]TunnelRule, error) {
	rows, err := s.db.Query(`SELECT ` + tunnelCols + ` FROM tunnel_rules ORDER BY rowid ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TunnelRule, 0)
	for rows.Next() {
		t, err := scanTunnel(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetTunnel(id string) (TunnelRule, error) {
	t, err := scanTunnel(s.db.QueryRow(`SELECT `+tunnelCols+` FROM tunnel_rules WHERE id = ?`, id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return TunnelRule{}, ErrNotFound
	}
	return t, err
}

func (s *Store) SetTunnelEnabled(id string, enabled bool) (TunnelRule, error) {
	return s.UpdateTunnel(id, TunnelRulePatch{Enabled: &enabled})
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
	stun := strings.TrimSpace(in.StunServer)
	if stun == "" {
		stun = "stun.miwifi.com"
	}
	dnsA := cleanStringList(in.DnsARecords, true)
	dnsTxt := cleanStringList(in.DnsTxtRecords, true)
	wh := false
	if in.WebhookEnabled != nil {
		wh = *in.WebhookEnabled
	}
	tg := true
	if in.TelegramEnabled != nil {
		tg = *in.TelegramEnabled
	}
	syncTargets := in.SyncTargets
	if len(syncTargets) == 0 {
		syncTargets = deriveSyncTargets(dnsA, dnsTxt, wh, tg)
	}
	id := strings.TrimSpace(in.ID)
	if id == "" {
		id = newID("tn")
	}
	sb, _ := json.Marshal(syncTargets)
	ab, _ := json.Marshal(dnsA)
	tb, _ := json.Marshal(dnsTxt)
	_, err := s.db.Exec(`
		INSERT INTO tunnel_rules (id, name, protocol, lan_port, public_ip, public_port, forward_target, enabled, sync_targets_json, stun_server, dns_a_json, dns_txt_json, webhook_enabled, telegram_enabled, notify_template)
		VALUES (?, ?, ?, ?, '', 0, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, name, proto, in.LanPort, target, boolToInt(enabled), string(sb), stun, string(ab), string(tb), boolToInt(wh), boolToInt(tg), strings.TrimSpace(in.NotifyTemplate))
	if err != nil {
		return TunnelRule{}, err
	}
	return s.GetTunnel(id)
}

func (s *Store) UpdateTunnel(id string, patch TunnelRulePatch) (TunnelRule, error) {
	cur, err := s.GetTunnel(id)
	if err != nil {
		return TunnelRule{}, err
	}
	if patch.Name != nil {
		cur.Name = strings.TrimSpace(*patch.Name)
	}
	if patch.Protocol != nil {
		p := strings.ToUpper(strings.TrimSpace(*patch.Protocol))
		if p == "TCP" || p == "UDP" {
			cur.Protocol = p
		}
	}
	if patch.LanPort != nil {
		if *patch.LanPort < 1 || *patch.LanPort > 65535 {
			return TunnelRule{}, errors.New("lanPort must be between 1 and 65535")
		}
		cur.LanPort = *patch.LanPort
	}
	if patch.ForwardTarget != nil {
		cur.ForwardTarget = strings.TrimSpace(*patch.ForwardTarget)
	}
	if patch.Enabled != nil {
		cur.Enabled = *patch.Enabled
	}
	if patch.StunServer != nil {
		cur.StunServer = strings.TrimSpace(*patch.StunServer)
		if cur.StunServer == "" {
			cur.StunServer = "stun.miwifi.com"
		}
	}
	recomputeSync := false
	if patch.DnsARecords != nil {
		cur.DnsARecords = cleanStringList(*patch.DnsARecords, true)
		recomputeSync = true
	}
	if patch.DnsTxtRecords != nil {
		cur.DnsTxtRecords = cleanStringList(*patch.DnsTxtRecords, true)
		recomputeSync = true
	}
	if patch.WebhookEnabled != nil {
		cur.WebhookEnabled = *patch.WebhookEnabled
		recomputeSync = true
	}
	if patch.TelegramEnabled != nil {
		cur.TelegramEnabled = *patch.TelegramEnabled
		recomputeSync = true
	}
	if patch.NotifyTemplate != nil {
		cur.NotifyTemplate = strings.TrimSpace(*patch.NotifyTemplate)
	}
	if patch.SyncTargets != nil {
		cur.SyncTargets = *patch.SyncTargets
	} else if recomputeSync {
		cur.SyncTargets = deriveSyncTargets(cur.DnsARecords, cur.DnsTxtRecords, cur.WebhookEnabled, cur.TelegramEnabled)
	}
	if cur.Name == "" || cur.ForwardTarget == "" {
		return TunnelRule{}, errors.New("name and forwardTarget cannot be empty")
	}

	sb, _ := json.Marshal(cur.SyncTargets)
	ab, _ := json.Marshal(cur.DnsARecords)
	tb, _ := json.Marshal(cur.DnsTxtRecords)
	_, err = s.db.Exec(`
		UPDATE tunnel_rules
		SET name=?, protocol=?, lan_port=?, forward_target=?, enabled=?, sync_targets_json=?, stun_server=?, dns_a_json=?, dns_txt_json=?, webhook_enabled=?, telegram_enabled=?, notify_template=?
		WHERE id=?`,
		cur.Name, cur.Protocol, cur.LanPort, cur.ForwardTarget, boolToInt(cur.Enabled),
		string(sb), cur.StunServer, string(ab), string(tb),
		boolToInt(cur.WebhookEnabled), boolToInt(cur.TelegramEnabled), cur.NotifyTemplate, id)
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

func deriveSyncTargets(dnsA, dnsTxt []string, webhook, tg bool) []string {
	var out []string
	if len(dnsA) > 0 && len(dnsTxt) > 0 {
		out = append(out, "CF A/TXT")
	} else if len(dnsA) > 0 {
		out = append(out, "CF A")
	} else if len(dnsTxt) > 0 {
		out = append(out, "CF TXT")
	}
	if webhook {
		out = append(out, "跳板机")
	}
	if tg {
		out = append(out, "TG")
	}
	return out
}
