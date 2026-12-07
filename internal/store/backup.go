package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// BackupTo creates a consistent online SQLite snapshot using VACUUM INTO.
func (s *Store) BackupTo(dstPath string) error {
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	_ = os.Remove(dstPath)
	escaped := strings.ReplaceAll(filepath.ToSlash(dstPath), "'", "''")
	if _, err := s.db.Exec(fmt.Sprintf("VACUUM INTO '%s'", escaped)); err != nil {
		return fmt.Errorf("sqlite vacuum into: %w", err)
	}
	return nil
}

// RestoreFrom atomically replaces all user-intent tables from a snapshot SQLite DB
// without closing or unlinking the active database file handle.
func (s *Store) RestoreFrom(srcPath string) error {
	if _, err := os.Stat(srcPath); err != nil {
		return fmt.Errorf("snapshot db missing: %w", err)
	}
	escaped := strings.ReplaceAll(filepath.ToSlash(srcPath), "'", "''")
	if _, err := s.db.Exec(fmt.Sprintf("ATTACH DATABASE '%s' AS snap", escaped)); err != nil {
		return fmt.Errorf("attach snapshot db: %w", err)
	}
	defer func() { _, _ = s.db.Exec("DETACH DATABASE snap") }()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	tables := []string{"proxy_rules", "tunnel_rules", "settings", "activity_logs"}
	for _, tbl := range tables {
		if _, err := tx.Exec("DELETE FROM main." + tbl); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("clear %s: %w", tbl, err)
		}
		if _, err := tx.Exec("INSERT INTO main." + tbl + " SELECT * FROM snap." + tbl); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("restore %s: %w", tbl, err)
		}
	}
	return tx.Commit()
}
