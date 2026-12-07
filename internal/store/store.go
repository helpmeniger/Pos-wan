// Package store is the internal SQLite database of MARWA SERVER MANAGER
// (database/server_manager.db, next to the executable).
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite" // pure Go SQLite driver
)

// Store wraps the SQLite database.
type Store struct {
	mu   sync.RWMutex
	db   *sql.DB
	path string
}

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("élément introuvable")

// Open opens (and creates) the database, then applies pending migrations inside transactions.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	s := &Store{path: path}
	if err := s.open(); err != nil {
		return nil, err
	}
	if err := s.migrate(context.Background()); err != nil {
		s.db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) open() error {
	dsn := "file:" + filepath.ToSlash(s.path) +
		"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("ouverture de la base: %w", err)
	}
	db.SetMaxOpenConns(4)
	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("accès à la base %s: %w", s.path, err)
	}
	s.db = db
	return nil
}

// DB returns the underlying handle.
func (s *Store) DB() *sql.DB {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.db
}

// Path returns the database file path.
func (s *Store) Path() string { return s.path }

// Close closes the database.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

// Tx runs fn inside a transaction.
func (s *Store) Tx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// BackupTo writes a consistent copy of the database to dst (VACUUM INTO).
func (s *Store) BackupTo(ctx context.Context, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	_ = os.Remove(dst)
	_, err := s.DB().ExecContext(ctx, "VACUUM INTO ?", dst)
	return err
}

// RestoreFrom replaces the database with the file at src (after validating it).
// A safety copy of the current database is written first to safetyCopy.
func (s *Store) RestoreFrom(ctx context.Context, src, safetyCopy string) error {
	probe, err := sql.Open("sqlite", "file:"+filepath.ToSlash(src)+"?mode=ro")
	if err != nil {
		return err
	}
	var res string
	err = probe.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&res)
	probe.Close()
	if err != nil || res != "ok" {
		return fmt.Errorf("sauvegarde invalide (%v %s)", err, res)
	}
	if safetyCopy != "" {
		if err := s.BackupTo(ctx, safetyCopy); err != nil {
			return fmt.Errorf("copie de sécurité impossible: %w", err)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.db.Close()
	for _, suffix := range []string{"-wal", "-shm"} {
		os.Remove(s.path + suffix)
	}
	data, err := os.ReadFile(src)
	if err == nil {
		err = os.WriteFile(s.path, data, 0o600)
	}
	if oerr := s.open(); oerr != nil {
		return fmt.Errorf("réouverture: %v (restauration: %v)", oerr, err)
	}
	if err != nil {
		return err
	}
	return s.migrateLocked(ctx)
}

// Integrity runs PRAGMA integrity_check.
func (s *Store) Integrity(ctx context.Context) (string, error) {
	var res string
	err := s.DB().QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&res)
	return res, err
}

// Vacuum compacts the database.
func (s *Store) Vacuum(ctx context.Context) error {
	_, err := s.DB().ExecContext(ctx, "VACUUM")
	return err
}

// TableStats returns row counts per table.
func (s *Store) TableStats(ctx context.Context) (map[string]int64, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		return nil, err
	}
	var names []string
	for rows.Next() {
		var n string
		rows.Scan(&n)
		names = append(names, n)
	}
	rows.Close()
	out := map[string]int64{}
	for _, n := range names {
		var c int64
		if err := s.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM "`+strings.ReplaceAll(n, `"`, ``)+`"`).Scan(&c); err == nil {
			out[n] = c
		}
	}
	return out, nil
}

// SchemaVersion returns the current migration version.
func (s *Store) SchemaVersion(ctx context.Context) (int, error) {
	var v sql.NullInt64
	err := s.DB().QueryRowContext(ctx, "SELECT MAX(version) FROM schema_migrations").Scan(&v)
	return int(v.Int64), err
}

func now() int64 { return time.Now().UTC().Unix() }

func ts(v int64) time.Time {
	if v == 0 {
		return time.Time{}
	}
	return time.Unix(v, 0).UTC()
}

func unix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UTC().Unix()
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
