package store

import (
	"context"
	"database/sql"
	"fmt"
)

// migrations are versioned and applied in order; never edit an applied migration, add a new one.
var migrations = []struct {
	Version int
	Name    string
	SQL     string
}{
	{1, "schéma initial", `
CREATE TABLE settings (key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_at INTEGER NOT NULL);
CREATE TABLE applications (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  folder TEXT NOT NULL DEFAULT '',
  local_url TEXT NOT NULL,
  local_port INTEGER NOT NULL,
  app_type TEXT NOT NULL DEFAULT 'web',
  technology TEXT NOT NULL DEFAULT '',
  database_kind TEXT NOT NULL DEFAULT '',
  database_host TEXT NOT NULL DEFAULT '',
  database_port INTEGER NOT NULL DEFAULT 0,
  public_host TEXT NOT NULL DEFAULT '',
  enabled INTEGER NOT NULL DEFAULT 0,
  https INTEGER NOT NULL DEFAULT 1,
  preserve_host INTEGER NOT NULL DEFAULT 1,
  rewrite_body INTEGER NOT NULL DEFAULT 1,
  blocked_paths TEXT NOT NULL DEFAULT '',
  health_path TEXT NOT NULL DEFAULT '',
  windows_service TEXT NOT NULL DEFAULT '',
  notes TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE UNIQUE INDEX idx_app_public_host ON applications(public_host) WHERE public_host <> '';
CREATE TABLE domains (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  ddns_provider TEXT NOT NULL DEFAULT '',
  ddns_config TEXT NOT NULL DEFAULT '{}',
  ddns_secret TEXT NOT NULL DEFAULT '',
  ddns_enabled INTEGER NOT NULL DEFAULT 0,
  last_ip TEXT NOT NULL DEFAULT '',
  last_check INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'unknown',
  status_detail TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL
);
CREATE TABLE ports (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  port INTEGER NOT NULL,
  protocol TEXT NOT NULL DEFAULT 'TCP',
  external_port INTEGER NOT NULL DEFAULT 0,
  purpose TEXT NOT NULL DEFAULT '',
  app_id INTEGER REFERENCES applications(id) ON DELETE SET NULL,
  firewall_rule TEXT NOT NULL DEFAULT '',
  router_method TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'unknown',
  created_at INTEGER NOT NULL,
  UNIQUE(port, protocol)
);
CREATE TABLE certificates (
  domain TEXT PRIMARY KEY,
  issuer TEXT NOT NULL DEFAULT '',
  not_before INTEGER NOT NULL DEFAULT 0,
  not_after INTEGER NOT NULL DEFAULT 0,
  source TEXT NOT NULL DEFAULT 'letsencrypt',
  status TEXT NOT NULL DEFAULT 'unknown',
  detail TEXT NOT NULL DEFAULT '',
  last_check INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE operations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  actor TEXT NOT NULL,
  category TEXT NOT NULL,
  action TEXT NOT NULL,
  target TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  details TEXT NOT NULL DEFAULT '',
  rollback TEXT NOT NULL DEFAULT '',
  rolled_back INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX idx_operations_ts ON operations(ts);
CREATE TABLE diagnostics (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  started_at INTEGER NOT NULL,
  finished_at INTEGER NOT NULL DEFAULT 0,
  kind TEXT NOT NULL,
  overall TEXT NOT NULL DEFAULT '',
  summary TEXT NOT NULL DEFAULT '',
  data TEXT NOT NULL DEFAULT '{}'
);
CREATE TABLE findings (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  diagnostic_id INTEGER NOT NULL REFERENCES diagnostics(id) ON DELETE CASCADE,
  code TEXT NOT NULL,
  title TEXT NOT NULL,
  severity TEXT NOT NULL,
  component TEXT NOT NULL,
  cause TEXT NOT NULL DEFAULT '',
  result TEXT NOT NULL DEFAULT '',
  solution TEXT NOT NULL DEFAULT '',
  auto_fix INTEGER NOT NULL DEFAULT 0,
  fix_id TEXT NOT NULL DEFAULT '',
  fix_result TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'open'
);
CREATE INDEX idx_findings_diag ON findings(diagnostic_id);
CREATE TABLE events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  level TEXT NOT NULL,
  source TEXT NOT NULL,
  message TEXT NOT NULL,
  data TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_events_ts ON events(ts);
CREATE TABLE notifications (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  level TEXT NOT NULL,
  title TEXT NOT NULL,
  message TEXT NOT NULL,
  read INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE reports (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  path TEXT NOT NULL,
  diagnostic_id INTEGER,
  size INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE backups (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  path TEXT NOT NULL,
  kind TEXT NOT NULL,
  size INTEGER NOT NULL DEFAULT 0,
  note TEXT NOT NULL DEFAULT ''
);
CREATE TABLE ip_history (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  ipv4 TEXT NOT NULL DEFAULT '',
  ipv6 TEXT NOT NULL DEFAULT ''
);
CREATE TABLE metrics (
  ts INTEGER NOT NULL,
  cpu REAL NOT NULL DEFAULT 0,
  ram REAL NOT NULL DEFAULT 0,
  disk REAL NOT NULL DEFAULT 0
);
CREATE INDEX idx_metrics_ts ON metrics(ts);
CREATE TABLE secrets (
  name TEXT PRIMARY KEY,
  ciphertext BLOB NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE TABLE admin_users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  last_login INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE login_attempts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  remote TEXT NOT NULL,
  username TEXT NOT NULL,
  success INTEGER NOT NULL
);
CREATE TABLE security_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  remote TEXT NOT NULL,
  host TEXT NOT NULL DEFAULT '',
  kind TEXT NOT NULL,
  detail TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_secevents_ts ON security_events(ts);
`},
}

func (s *Store) migrate(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.migrateLocked(ctx)
}

func (s *Store) migrateLocked(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, name TEXT NOT NULL, applied_at INTEGER NOT NULL)`); err != nil {
		return err
	}
	var cur sql.NullInt64
	if err := s.db.QueryRowContext(ctx, "SELECT MAX(version) FROM schema_migrations").Scan(&cur); err != nil {
		return err
	}
	for _, m := range migrations {
		if int64(m.Version) <= cur.Int64 {
			continue
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d (%s): %w", m.Version, m.Name, err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version,name,applied_at) VALUES(?,?,?)", m.Version, m.Name, now()); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// LatestVersion is the schema version expected by this build.
func LatestVersion() int { return migrations[len(migrations)-1].Version }
