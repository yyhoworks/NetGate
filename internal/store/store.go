package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
  extra_hosts_json TEXT NOT NULL DEFAULT '[]',
  target TEXT NOT NULL,
  mode TEXT NOT NULL DEFAULT 'always',
  enabled INTEGER NOT NULL DEFAULT 1,
  temp_until INTEGER NOT NULL DEFAULT 0,
  preset TEXT NOT NULL DEFAULT '自定义',
  websocket INTEGER NOT NULL DEFAULT 0,
  tls_insecure INTEGER NOT NULL DEFAULT 0,
  lan_only INTEGER NOT NULL DEFAULT 0,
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
  sync_targets_json TEXT NOT NULL DEFAULT '[]',
  stun_server TEXT NOT NULL DEFAULT 'stun.miwifi.com',
  dns_a_json TEXT NOT NULL DEFAULT '[]',
  dns_txt_json TEXT NOT NULL DEFAULT '[]',
  webhook_enabled INTEGER NOT NULL DEFAULT 0,
  telegram_enabled INTEGER NOT NULL DEFAULT 1,
  notify_template TEXT NOT NULL DEFAULT ''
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

	// Idempotent column upgrades for existing v0.1/v0.2 databases
	alters := []struct {
		table, col, def string
	}{
		{"proxy_rules", "extra_hosts_json", "TEXT NOT NULL DEFAULT '[]'"},
		{"proxy_rules", "lan_only", "INTEGER NOT NULL DEFAULT 0"},
		{"tunnel_rules", "stun_server", "TEXT NOT NULL DEFAULT 'stun.miwifi.com'"},
		{"tunnel_rules", "dns_a_json", "TEXT NOT NULL DEFAULT '[]'"},
		{"tunnel_rules", "dns_txt_json", "TEXT NOT NULL DEFAULT '[]'"},
		{"tunnel_rules", "webhook_enabled", "INTEGER NOT NULL DEFAULT 0"},
		{"tunnel_rules", "telegram_enabled", "INTEGER NOT NULL DEFAULT 1"},
		{"tunnel_rules", "notify_template", "TEXT NOT NULL DEFAULT ''"},
	}
	for _, a := range alters {
		if err := s.ensureColumn(a.table, a.col, a.def); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ensureColumn(table, col, colDef string) error {
	rows, err := s.db.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == col {
			return nil
		}
	}
	_, err = s.db.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, col, colDef))
	return err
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

func cleanStringList(items []string, lower bool) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, raw := range items {
		s := strings.TrimSpace(raw)
		if lower {
			s = strings.ToLower(s)
		}
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}
