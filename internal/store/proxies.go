package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

func (s *Store) ListProxies(now time.Time) ([]ProxyRule, error) {
	rows, err := s.db.Query(`
		SELECT id, name, host, extra_hosts_json, target, mode, enabled, temp_until, preset, websocket, tls_insecure, lan_only
		FROM proxy_rules
		ORDER BY sort_order ASC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ProxyRule, 0)
	nowUnix := now.Unix()
	for rows.Next() {
		var r ProxyRule
		var extraJSON string
		var enabled, ws, tlsIns, lanOnly int
		if err := rows.Scan(&r.ID, &r.Name, &r.Host, &extraJSON, &r.Target, &r.Mode, &enabled, &r.TempUntil, &r.Preset, &ws, &tlsIns, &lanOnly); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(extraJSON), &r.ExtraHosts)
		r.Enabled = enabled != 0
		r.Websocket = ws != 0
		r.TLSInsecureSkipVerify = tlsIns != 0
		r.LanOnly = lanOnly != 0
		if r.TempUntil > nowUnix {
			r.TempRemainingSec = int(r.TempUntil - nowUnix)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetProxy(id string, now time.Time) (ProxyRule, error) {
	var r ProxyRule
	var extraJSON string
	var enabled, ws, tlsIns, lanOnly int
	err := s.db.QueryRow(`
		SELECT id, name, host, extra_hosts_json, target, mode, enabled, temp_until, preset, websocket, tls_insecure, lan_only
		FROM proxy_rules WHERE id = ?`, id).
		Scan(&r.ID, &r.Name, &r.Host, &extraJSON, &r.Target, &r.Mode, &enabled, &r.TempUntil, &r.Preset, &ws, &tlsIns, &lanOnly)
	if errors.Is(err, sql.ErrNoRows) {
		return ProxyRule{}, ErrNotFound
	}
	if err != nil {
		return ProxyRule{}, err
	}
	_ = json.Unmarshal([]byte(extraJSON), &r.ExtraHosts)
	r.Enabled = enabled != 0
	r.Websocket = ws != 0
	r.TLSInsecureSkipVerify = tlsIns != 0
	r.LanOnly = lanOnly != 0
	if r.TempUntil > now.Unix() {
		r.TempRemainingSec = int(r.TempUntil - now.Unix())
	}
	return r, nil
}

func (s *Store) CreateProxy(in ProxyRuleInput, now time.Time) (ProxyRule, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Host = strings.TrimSpace(strings.ToLower(in.Host))
	in.Target = strings.TrimSpace(in.Target)
	if in.Name == "" || in.Host == "" || in.Target == "" {
		return ProxyRule{}, errors.New("name, host and target are required")
	}
	mode := in.Mode
	if mode != "always" && mode != "admin" && mode != "other" {
		mode = "always"
	}
	enabled := mode == "always"
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	preset := strings.TrimSpace(in.Preset)
	if preset == "" {
		preset = "自定义"
	}
	extras := filterExtraHosts(in.Host, in.ExtraHosts)
	extraJSON, _ := json.Marshal(extras)
	id := newID("px")
	_, err := s.db.Exec(`
		INSERT INTO proxy_rules (id, name, host, extra_hosts_json, target, mode, enabled, temp_until, preset, websocket, tls_insecure, lan_only, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, 0, ?)`,
		id, in.Name, in.Host, string(extraJSON), in.Target, mode, boolToInt(enabled), preset,
		boolToInt(in.Websocket), boolToInt(in.TLSInsecureSkipVerify), boolToInt(in.LanOnly), now.Unix())
	if err != nil {
		return ProxyRule{}, err
	}
	return s.GetProxy(id, now)
}

func (s *Store) UpdateProxy(id string, patch ProxyRulePatch, now time.Time) (ProxyRule, error) {
	cur, err := s.GetProxy(id, now)
	if err != nil {
		return ProxyRule{}, err
	}
	if patch.Name != nil {
		cur.Name = strings.TrimSpace(*patch.Name)
	}
	if patch.Host != nil {
		cur.Host = strings.TrimSpace(strings.ToLower(*patch.Host))
	}
	if patch.ExtraHosts != nil {
		cur.ExtraHosts = filterExtraHosts(cur.Host, *patch.ExtraHosts)
	}
	if patch.Target != nil {
		cur.Target = strings.TrimSpace(*patch.Target)
	}
	if patch.Mode != nil {
		cur.Mode = *patch.Mode
	}
	if patch.Enabled != nil {
		cur.Enabled = *patch.Enabled
	}
	if patch.Preset != nil {
		cur.Preset = strings.TrimSpace(*patch.Preset)
	}
	if patch.Websocket != nil {
		cur.Websocket = *patch.Websocket
	}
	if patch.TLSInsecureSkipVerify != nil {
		cur.TLSInsecureSkipVerify = *patch.TLSInsecureSkipVerify
	}
	if patch.LanOnly != nil {
		cur.LanOnly = *patch.LanOnly
	}
	if cur.Name == "" || cur.Host == "" || cur.Target == "" {
		return ProxyRule{}, errors.New("name, host and target cannot be empty")
	}
	extraJSON, _ := json.Marshal(filterExtraHosts(cur.Host, cur.ExtraHosts))
	_, err = s.db.Exec(`
		UPDATE proxy_rules
		SET name = ?, host = ?, extra_hosts_json = ?, target = ?, mode = ?, enabled = ?, preset = ?, websocket = ?, tls_insecure = ?, lan_only = ?
		WHERE id = ?`,
		cur.Name, cur.Host, string(extraJSON), cur.Target, cur.Mode, boolToInt(cur.Enabled), cur.Preset,
		boolToInt(cur.Websocket), boolToInt(cur.TLSInsecureSkipVerify), boolToInt(cur.LanOnly), id)
	if err != nil {
		return ProxyRule{}, err
	}
	return s.GetProxy(id, now)
}

func (s *Store) SetProxyTempOpen(id string, minutes int, now time.Time) (ProxyRule, error) {
	if _, err := s.GetProxy(id, now); err != nil {
		return ProxyRule{}, err
	}
	var until int64
	if minutes > 0 {
		until = now.Add(time.Duration(minutes) * time.Minute).Unix()
	}
	if _, err := s.db.Exec(`UPDATE proxy_rules SET temp_until = ? WHERE id = ?`, until, id); err != nil {
		return ProxyRule{}, err
	}
	return s.GetProxy(id, now)
}

func (s *Store) ExpireTempProxies(now time.Time) ([]string, error) {
	rows, err := s.db.Query(`SELECT name FROM proxy_rules WHERE temp_until > 0 AND temp_until <= ?`, now.Unix())
	if err != nil {
		return nil, err
	}
	var expired []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			return nil, err
		}
		expired = append(expired, name)
	}
	_ = rows.Close()
	if len(expired) == 0 {
		return nil, nil
	}
	if _, err := s.db.Exec(`UPDATE proxy_rules SET temp_until = 0 WHERE temp_until > 0 AND temp_until <= ?`, now.Unix()); err != nil {
		return nil, err
	}
	return expired, nil
}

func (s *Store) DeleteProxy(id string) error {
	res, err := s.db.Exec(`DELETE FROM proxy_rules WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// RestoreProxyRow re-inserts or overwrites a proxy rule verbatim (used for compensating rollback).
func (s *Store) RestoreProxyRow(r ProxyRule) error {
	extraJSON, _ := json.Marshal(filterExtraHosts(r.Host, r.ExtraHosts))
	_, err := s.db.Exec(`
		INSERT INTO proxy_rules (id, name, host, extra_hosts_json, target, mode, enabled, temp_until, preset, websocket, tls_insecure, lan_only, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name, host=excluded.host, extra_hosts_json=excluded.extra_hosts_json, target=excluded.target, mode=excluded.mode,
			enabled=excluded.enabled, temp_until=excluded.temp_until, preset=excluded.preset,
			websocket=excluded.websocket, tls_insecure=excluded.tls_insecure, lan_only=excluded.lan_only`,
		r.ID, r.Name, r.Host, string(extraJSON), r.Target, r.Mode, boolToInt(r.Enabled), r.TempUntil,
		r.Preset, boolToInt(r.Websocket), boolToInt(r.TLSInsecureSkipVerify), boolToInt(r.LanOnly), time.Now().Unix())
	return err
}

// ListExpiredTempProxyNames returns names of rules whose temporary window has elapsed without clearing them.
func (s *Store) ListExpiredTempProxyNames(now time.Time) ([]string, error) {
	rows, err := s.db.Query(`SELECT name FROM proxy_rules WHERE temp_until > 0 AND temp_until <= ?`, now.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var expired []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		expired = append(expired, name)
	}
	return expired, rows.Err()
}

func filterExtraHosts(primary string, extras []string) []string {
	primary = strings.TrimSpace(strings.ToLower(primary))
	cleaned := cleanStringList(extras, true)
	out := make([]string, 0, len(cleaned))
	for _, h := range cleaned {
		if h != primary {
			out = append(out, h)
		}
	}
	return out
}
