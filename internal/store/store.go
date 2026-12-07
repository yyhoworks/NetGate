package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("record not found")

type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)", filepath.ToSlash(dbPath))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS proxy_rules (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  host TEXT NOT NULL UNIQUE,
  target TEXT NOT NULL,
  mode TEXT NOT NULL DEFAULT 'always',
  enabled INTEGER NOT NULL DEFAULT 1,
  temp_until INTEGER NOT NULL DEFAULT 0,
  preset TEXT NOT NULL DEFAULT '自定义',
  websocket INTEGER NOT NULL DEFAULT 0,
  tls_insecure INTEGER NOT NULL DEFAULT 0,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS tunnel_rules (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  protocol TEXT NOT NULL,
  lan_port INTEGER NOT NULL,
  public_ip TEXT NOT NULL DEFAULT '',
  public_port INTEGER NOT NULL DEFAULT 0,
  forward_target TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1,
  sync_targets_json TEXT NOT NULL DEFAULT '[]'
);

CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS activity_logs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts TEXT NOT NULL,
  category TEXT NOT NULL,
  level TEXT NOT NULL,
  message TEXT NOT NULL,
  duration_ms INTEGER NOT NULL DEFAULT 0
);`
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("migrate sqlite schema: %w", err)
	}
	return nil
}

func (s *Store) ListTunnels() ([]TunnelRule, error) {
	rows, err := s.db.Query(`
		SELECT id, name, protocol, lan_port, public_ip, public_port, forward_target, enabled, sync_targets_json
		FROM tunnel_rules ORDER BY rowid ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TunnelRule, 0)
	for rows.Next() {
		var t TunnelRule
		var en int
		var syncJSON string
		if err := rows.Scan(&t.ID, &t.Name, &t.Protocol, &t.LanPort, &t.PublicIP, &t.PublicPort, &t.ForwardTarget, &en, &syncJSON); err != nil {
			return nil, err
		}
		t.Enabled = en != 0
		_ = json.Unmarshal([]byte(syncJSON), &t.SyncTargets)
		if t.SyncTargets == nil {
			t.SyncTargets = []string{}
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetSettings() (Settings, error) {
	cfg := Settings{
		ZoneName:                  "example.com",
		NetInterface:              "eth0",
		IkuaiEndpoint:             "http://192.168.1.1",
		WebhookURL:                "https://hook.example.test/port-sync",
		TelegramProxyURL:          "http://192.168.1.3:7890",
		TelegramChatID:            os.Getenv("TG_CHAT_ID"),
		DdnsIntervalSec:           300,
		CloudflareTokenConfigured: os.Getenv("CF_API_TOKEN") != "",
		TelegramConfigured:        os.Getenv("TG_BOT_TOKEN") != "",
	}
	rows, err := s.db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return cfg, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return cfg, err
		}
		switch k {
		case "zone_name":
			if strings.TrimSpace(v) != "" {
				cfg.ZoneName = v
			}
		case "net_interface":
			if strings.TrimSpace(v) != "" {
				cfg.NetInterface = v
			}
		case "ikuai_endpoint":
			cfg.IkuaiEndpoint = v
		case "webhook_url":
			cfg.WebhookURL = v
		case "telegram_proxy_url":
			cfg.TelegramProxyURL = v
		case "telegram_chat_id":
			cfg.TelegramChatID = v
		case "ddns_interval_sec":
			var sec int
			if _, err := fmt.Sscanf(v, "%d", &sec); err == nil && sec >= 60 {
				cfg.DdnsIntervalSec = sec
			}
		}
	}
	return cfg, rows.Err()
}

var (
	validZoneRe  = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
	validIfaceRe = regexp.MustCompile(`^[a-zA-Z0-9._:-]+$`)
)

func (s *Store) SaveSettings(cfg Settings) (Settings, error) {
	if cfg.DdnsIntervalSec < 60 || cfg.DdnsIntervalSec > 3600 {
		return Settings{}, errors.New("ddnsIntervalSec must be between 60 and 3600")
	}
	zone := strings.TrimSpace(strings.ToLower(cfg.ZoneName))
	if zone == "" {
		zone = "example.com"
	}
	if !validZoneRe.MatchString(zone) {
		return Settings{}, errors.New("invalid zoneName: must be a valid domain like example.com")
	}
	iface := strings.TrimSpace(cfg.NetInterface)
	if iface == "" {
		iface = "eth0"
	}
	if !validIfaceRe.MatchString(iface) {
		return Settings{}, errors.New("invalid netInterface name")
	}
	pairs := map[string]string{
		"zone_name":          zone,
		"net_interface":      iface,
		"ikuai_endpoint":     strings.TrimSpace(cfg.IkuaiEndpoint),
		"webhook_url":        strings.TrimSpace(cfg.WebhookURL),
		"telegram_proxy_url": strings.TrimSpace(cfg.TelegramProxyURL),
		"telegram_chat_id":   strings.TrimSpace(cfg.TelegramChatID),
		"ddns_interval_sec":  fmt.Sprintf("%d", cfg.DdnsIntervalSec),
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Settings{}, err
	}
	for k, v := range pairs {
		if _, err := tx.Exec(`INSERT INTO settings(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, k, v); err != nil {
			_ = tx.Rollback()
			return Settings{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Settings{}, err
	}
	return s.GetSettings()
}

func (s *Store) AppendLog(category, level, message string, durationMs int, now time.Time) error {
	_, err := s.db.Exec(
		`INSERT INTO activity_logs(ts, category, level, message, duration_ms) VALUES(?, ?, ?, ?, ?)`,
		now.Format("15:04:05"), category, level, message, durationMs,
	)
	if err != nil {
		return err
	}
	_, _ = s.db.Exec(`DELETE FROM activity_logs WHERE id NOT IN (SELECT id FROM activity_logs ORDER BY id DESC LIMIT 200)`)
	return nil
}

func (s *Store) ListLogs(limit int) ([]ActivityLog, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(`SELECT ts, category, level, message, duration_ms FROM activity_logs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ActivityLog, 0)
	for rows.Next() {
		var l ActivityLog
		if err := rows.Scan(&l.Timestamp, &l.Category, &l.Level, &l.Message, &l.DurationMs); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func newID(prefix string) string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b[:]))
}
