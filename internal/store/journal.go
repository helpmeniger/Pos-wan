package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ---------- operations (audit trail with rollback data) ----------

// Operation is an audited action performed by the manager.
type Operation struct {
	ID         int64     `json:"id"`
	TS         time.Time `json:"ts"`
	Actor      string    `json:"actor"`
	Category   string    `json:"category"`
	Action     string    `json:"action"`
	Target     string    `json:"target"`
	Status     string    `json:"status"`
	Details    string    `json:"details"`
	Rollback   string    `json:"rollback"`
	RolledBack bool      `json:"rolled_back"`
}

// AddOperation records an operation and returns its id.
func (s *Store) AddOperation(ctx context.Context, o *Operation) (int64, error) {
	res, err := s.DB().ExecContext(ctx, `INSERT INTO operations(ts,actor,category,action,target,status,details,rollback) VALUES(?,?,?,?,?,?,?,?)`,
		now(), o.Actor, o.Category, o.Action, o.Target, o.Status, o.Details, o.Rollback)
	if err != nil {
		return 0, err
	}
	o.ID, _ = res.LastInsertId()
	return o.ID, nil
}

// MarkRolledBack flags an operation as reverted.
func (s *Store) MarkRolledBack(ctx context.Context, id int64) error {
	_, err := s.DB().ExecContext(ctx, "UPDATE operations SET rolled_back=1 WHERE id=?", id)
	return err
}

// GetOperation returns an operation.
func (s *Store) GetOperation(ctx context.Context, id int64) (*Operation, error) {
	ops, err := s.queryOps(ctx, "WHERE id=?", id)
	if err != nil {
		return nil, err
	}
	if len(ops) == 0 {
		return nil, ErrNotFound
	}
	return ops[0], nil
}

// ListOperations returns the latest operations.
func (s *Store) ListOperations(ctx context.Context, limit int) ([]*Operation, error) {
	return s.queryOps(ctx, "ORDER BY id DESC LIMIT ?", limit)
}

func (s *Store) queryOps(ctx context.Context, where string, args ...any) ([]*Operation, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT id,ts,actor,category,action,target,status,details,rollback,rolled_back FROM operations "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Operation
	for rows.Next() {
		var o Operation
		var t int64
		var rb int
		if err := rows.Scan(&o.ID, &t, &o.Actor, &o.Category, &o.Action, &o.Target, &o.Status, &o.Details, &o.Rollback, &rb); err != nil {
			return nil, err
		}
		o.TS, o.RolledBack = ts(t), rb == 1
		out = append(out, &o)
	}
	return out, rows.Err()
}

// ---------- diagnostics & findings ----------

// Diagnostic is one execution of the diagnostic engine.
type Diagnostic struct {
	ID         int64      `json:"id"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt time.Time  `json:"finished_at"`
	Kind       string     `json:"kind"`
	Overall    string     `json:"overall"`
	Summary    string     `json:"summary"`
	Data       string     `json:"data"`
	Findings   []*Finding `json:"findings,omitempty"`
}

// Finding is a detected problem (or information).
type Finding struct {
	ID           int64  `json:"id"`
	DiagnosticID int64  `json:"diagnostic_id"`
	Code         string `json:"code"`
	Title        string `json:"title"`
	Severity     string `json:"severity"`
	Component    string `json:"component"`
	Cause        string `json:"cause"`
	Result       string `json:"result"`
	Solution     string `json:"solution"`
	AutoFix      bool   `json:"auto_fix"`
	FixID        string `json:"fix_id"`
	FixResult    string `json:"fix_result"`
	Status       string `json:"status"`
}

// SaveDiagnostic stores a diagnostic and its findings in one transaction.
func (s *Store) SaveDiagnostic(ctx context.Context, d *Diagnostic) error {
	return s.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "INSERT INTO diagnostics(started_at,finished_at,kind,overall,summary,data) VALUES(?,?,?,?,?,?)",
			unix(d.StartedAt), unix(d.FinishedAt), d.Kind, d.Overall, d.Summary, d.Data)
		if err != nil {
			return err
		}
		d.ID, _ = res.LastInsertId()
		for _, f := range d.Findings {
			f.DiagnosticID = d.ID
			if f.Status == "" {
				f.Status = "open"
			}
			r, err := tx.ExecContext(ctx, `INSERT INTO findings(diagnostic_id,code,title,severity,component,cause,result,solution,auto_fix,fix_id,fix_result,status)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, d.ID, f.Code, f.Title, f.Severity, f.Component, f.Cause, f.Result, f.Solution, b2i(f.AutoFix), f.FixID, f.FixResult, f.Status)
			if err != nil {
				return err
			}
			f.ID, _ = r.LastInsertId()
		}
		return nil
	})
}

// ListDiagnostics returns the latest diagnostics (without findings).
func (s *Store) ListDiagnostics(ctx context.Context, limit int) ([]*Diagnostic, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT id,started_at,finished_at,kind,overall,summary FROM diagnostics ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Diagnostic
	for rows.Next() {
		var d Diagnostic
		var a, b int64
		if err := rows.Scan(&d.ID, &a, &b, &d.Kind, &d.Overall, &d.Summary); err != nil {
			return nil, err
		}
		d.StartedAt, d.FinishedAt = ts(a), ts(b)
		out = append(out, &d)
	}
	return out, rows.Err()
}

// GetDiagnostic returns a diagnostic with its findings.
func (s *Store) GetDiagnostic(ctx context.Context, id int64) (*Diagnostic, error) {
	var d Diagnostic
	var a, b int64
	err := s.DB().QueryRowContext(ctx, "SELECT id,started_at,finished_at,kind,overall,summary,data FROM diagnostics WHERE id=?", id).
		Scan(&d.ID, &a, &b, &d.Kind, &d.Overall, &d.Summary, &d.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	d.StartedAt, d.FinishedAt = ts(a), ts(b)
	d.Findings, err = s.findings(ctx, "WHERE diagnostic_id=? ORDER BY id", id)
	return &d, err
}

// LatestDiagnostic returns the most recent diagnostic of a kind ("" = any).
func (s *Store) LatestDiagnostic(ctx context.Context, kind string) (*Diagnostic, error) {
	var id int64
	q, args := "SELECT id FROM diagnostics ORDER BY id DESC LIMIT 1", []any{}
	if kind != "" {
		q, args = "SELECT id FROM diagnostics WHERE kind=? ORDER BY id DESC LIMIT 1", []any{kind}
	}
	if err := s.DB().QueryRowContext(ctx, q, args...).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s.GetDiagnostic(ctx, id)
}

// GetFinding returns one finding.
func (s *Store) GetFinding(ctx context.Context, id int64) (*Finding, error) {
	fs, err := s.findings(ctx, "WHERE id=?", id)
	if err != nil {
		return nil, err
	}
	if len(fs) == 0 {
		return nil, ErrNotFound
	}
	return fs[0], nil
}

// UpdateFindingFix stores the verified result of a repair.
func (s *Store) UpdateFindingFix(ctx context.Context, id int64, status, result string) error {
	_, err := s.DB().ExecContext(ctx, "UPDATE findings SET status=?, fix_result=? WHERE id=?", status, result, id)
	return err
}

func (s *Store) findings(ctx context.Context, where string, args ...any) ([]*Finding, error) {
	rows, err := s.DB().QueryContext(ctx, `SELECT id,diagnostic_id,code,title,severity,component,cause,result,solution,auto_fix,fix_id,fix_result,status FROM findings `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Finding
	for rows.Next() {
		var f Finding
		var af int
		if err := rows.Scan(&f.ID, &f.DiagnosticID, &f.Code, &f.Title, &f.Severity, &f.Component, &f.Cause, &f.Result, &f.Solution, &af, &f.FixID, &f.FixResult, &f.Status); err != nil {
			return nil, err
		}
		f.AutoFix = af == 1
		out = append(out, &f)
	}
	return out, rows.Err()
}

// ---------- events / notifications ----------

// Event is a log entry kept in the database.
type Event struct {
	ID      int64     `json:"id"`
	TS      time.Time `json:"ts"`
	Level   string    `json:"level"`
	Source  string    `json:"source"`
	Message string    `json:"message"`
	Data    string    `json:"data"`
}

// AddEvent records an event.
func (s *Store) AddEvent(ctx context.Context, level, source, msg, data string) error {
	_, err := s.DB().ExecContext(ctx, "INSERT INTO events(ts,level,source,message,data) VALUES(?,?,?,?,?)", now(), level, source, msg, data)
	return err
}

// ListEvents returns events filtered by level/source.
func (s *Store) ListEvents(ctx context.Context, level, source string, limit int) ([]*Event, error) {
	q := "SELECT id,ts,level,source,message,data FROM events WHERE 1=1"
	var args []any
	if level != "" {
		q += " AND level=?"
		args = append(args, level)
	}
	if source != "" {
		q += " AND source=?"
		args = append(args, source)
	}
	q += " ORDER BY id DESC LIMIT ?"
	args = append(args, limit)
	rows, err := s.DB().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Event
	for rows.Next() {
		var e Event
		var t int64
		if err := rows.Scan(&e.ID, &t, &e.Level, &e.Source, &e.Message, &e.Data); err != nil {
			return nil, err
		}
		e.TS = ts(t)
		out = append(out, &e)
	}
	return out, rows.Err()
}

// CountEventsSince counts events of a level since t.
func (s *Store) CountEventsSince(ctx context.Context, level string, t time.Time) int {
	var n int
	s.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE level=? AND ts>=?", level, unix(t)).Scan(&n)
	return n
}

// Notification is a user-facing alert.
type Notification struct {
	ID      int64     `json:"id"`
	TS      time.Time `json:"ts"`
	Level   string    `json:"level"`
	Title   string    `json:"title"`
	Message string    `json:"message"`
	Read    bool      `json:"read"`
}

// AddNotification stores a notification.
func (s *Store) AddNotification(ctx context.Context, level, title, msg string) error {
	_, err := s.DB().ExecContext(ctx, "INSERT INTO notifications(ts,level,title,message) VALUES(?,?,?,?)", now(), level, title, msg)
	return err
}

// ListNotifications returns notifications.
func (s *Store) ListNotifications(ctx context.Context, limit int) ([]*Notification, int, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT id,ts,level,title,message,read FROM notifications ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []*Notification
	for rows.Next() {
		var n Notification
		var t int64
		var r int
		if err := rows.Scan(&n.ID, &t, &n.Level, &n.Title, &n.Message, &r); err != nil {
			return nil, 0, err
		}
		n.TS, n.Read = ts(t), r == 1
		out = append(out, &n)
	}
	var unread int
	s.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM notifications WHERE read=0").Scan(&unread)
	return out, unread, rows.Err()
}

// MarkNotificationsRead marks all notifications as read.
func (s *Store) MarkNotificationsRead(ctx context.Context) error {
	_, err := s.DB().ExecContext(ctx, "UPDATE notifications SET read=1 WHERE read=0")
	return err
}

// ---------- reports & backups ----------

// FileRecord is a generated report or backup.
type FileRecord struct {
	ID           int64     `json:"id"`
	TS           time.Time `json:"ts"`
	Path         string    `json:"path"`
	Kind         string    `json:"kind,omitempty"`
	Size         int64     `json:"size"`
	Note         string    `json:"note,omitempty"`
	DiagnosticID int64     `json:"diagnostic_id,omitempty"`
}

// AddReport records a generated report.
func (s *Store) AddReport(ctx context.Context, path string, diagID, size int64) (int64, error) {
	res, err := s.DB().ExecContext(ctx, "INSERT INTO reports(ts,path,diagnostic_id,size) VALUES(?,?,?,?)", now(), path, diagID, size)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListReports returns reports.
func (s *Store) ListReports(ctx context.Context) ([]*FileRecord, error) {
	return s.files(ctx, "SELECT id,ts,path,'',size,'',COALESCE(diagnostic_id,0) FROM reports ORDER BY id DESC LIMIT 200")
}

// GetReport returns one report.
func (s *Store) GetReport(ctx context.Context, id int64) (*FileRecord, error) {
	fs, err := s.files(ctx, "SELECT id,ts,path,'',size,'',COALESCE(diagnostic_id,0) FROM reports WHERE id=?", id)
	if err != nil {
		return nil, err
	}
	if len(fs) == 0 {
		return nil, ErrNotFound
	}
	return fs[0], nil
}

// AddBackup records a backup.
func (s *Store) AddBackup(ctx context.Context, path, kind, note string, size int64) (int64, error) {
	res, err := s.DB().ExecContext(ctx, "INSERT INTO backups(ts,path,kind,size,note) VALUES(?,?,?,?,?)", now(), path, kind, size, note)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListBackups returns backups.
func (s *Store) ListBackups(ctx context.Context) ([]*FileRecord, error) {
	return s.files(ctx, "SELECT id,ts,path,kind,size,note,0 FROM backups ORDER BY id DESC LIMIT 500")
}

// GetBackup returns a backup.
func (s *Store) GetBackup(ctx context.Context, id int64) (*FileRecord, error) {
	fs, err := s.files(ctx, "SELECT id,ts,path,kind,size,note,0 FROM backups WHERE id=?", id)
	if err != nil {
		return nil, err
	}
	if len(fs) == 0 {
		return nil, ErrNotFound
	}
	return fs[0], nil
}

// DeleteBackupRecord removes a backup record.
func (s *Store) DeleteBackupRecord(ctx context.Context, id int64) error {
	_, err := s.DB().ExecContext(ctx, "DELETE FROM backups WHERE id=?", id)
	return err
}

func (s *Store) files(ctx context.Context, q string, args ...any) ([]*FileRecord, error) {
	rows, err := s.DB().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*FileRecord
	for rows.Next() {
		var f FileRecord
		var t int64
		if err := rows.Scan(&f.ID, &t, &f.Path, &f.Kind, &f.Size, &f.Note, &f.DiagnosticID); err != nil {
			return nil, err
		}
		f.TS = ts(t)
		out = append(out, &f)
	}
	return out, rows.Err()
}

// ---------- ip history & metrics ----------

// IPRecord is an observed public IP.
type IPRecord struct {
	TS   time.Time `json:"ts"`
	IPv4 string    `json:"ipv4"`
	IPv6 string    `json:"ipv6"`
}

// RecordIP stores the public IP if it differs from the last one. Returns true when it changed.
func (s *Store) RecordIP(ctx context.Context, v4, v6 string) (changed bool, prev IPRecord, err error) {
	var t int64
	e := s.DB().QueryRowContext(ctx, "SELECT ts,ipv4,ipv6 FROM ip_history ORDER BY id DESC LIMIT 1").Scan(&t, &prev.IPv4, &prev.IPv6)
	prev.TS = ts(t)
	if e == nil && prev.IPv4 == v4 && prev.IPv6 == v6 {
		return false, prev, nil
	}
	if _, err = s.DB().ExecContext(ctx, "INSERT INTO ip_history(ts,ipv4,ipv6) VALUES(?,?,?)", now(), v4, v6); err != nil {
		return false, prev, err
	}
	return e == nil, prev, nil
}

// IPHistory returns IP changes.
func (s *Store) IPHistory(ctx context.Context, limit int) ([]*IPRecord, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT ts,ipv4,ipv6 FROM ip_history ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*IPRecord
	for rows.Next() {
		var r IPRecord
		var t int64
		if err := rows.Scan(&t, &r.IPv4, &r.IPv6); err != nil {
			return nil, err
		}
		r.TS = ts(t)
		out = append(out, &r)
	}
	return out, rows.Err()
}

// Metric is a resource usage sample.
type Metric struct {
	TS   time.Time `json:"ts"`
	CPU  float64   `json:"cpu"`
	RAM  float64   `json:"ram"`
	Disk float64   `json:"disk"`
}

// AddMetric stores a sample and prunes samples older than 7 days.
func (s *Store) AddMetric(ctx context.Context, m Metric) error {
	_, err := s.DB().ExecContext(ctx, "INSERT INTO metrics(ts,cpu,ram,disk) VALUES(?,?,?,?)", now(), m.CPU, m.RAM, m.Disk)
	s.DB().ExecContext(ctx, "DELETE FROM metrics WHERE ts<?", now()-7*86400)
	return err
}

// Metrics returns samples since t.
func (s *Store) Metrics(ctx context.Context, since time.Time) ([]*Metric, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT ts,cpu,ram,disk FROM metrics WHERE ts>=? ORDER BY ts", unix(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Metric
	for rows.Next() {
		var m Metric
		var t int64
		if err := rows.Scan(&t, &m.CPU, &m.RAM, &m.Disk); err != nil {
			return nil, err
		}
		m.TS = ts(t)
		out = append(out, &m)
	}
	return out, rows.Err()
}

// ---------- secrets ----------

// PutSecret stores an encrypted secret.
func (s *Store) PutSecret(ctx context.Context, name string, ciphertext []byte) error {
	_, err := s.DB().ExecContext(ctx, `INSERT INTO secrets(name,ciphertext,created_at) VALUES(?,?,?)
ON CONFLICT(name) DO UPDATE SET ciphertext=excluded.ciphertext`, name, ciphertext, now())
	return err
}

// GetSecret returns the ciphertext of a secret.
func (s *Store) GetSecret(ctx context.Context, name string) ([]byte, error) {
	var b []byte
	err := s.DB().QueryRowContext(ctx, "SELECT ciphertext FROM secrets WHERE name=?", name).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return b, err
}

// DeleteSecret removes a secret.
func (s *Store) DeleteSecret(ctx context.Context, name string) error {
	_, err := s.DB().ExecContext(ctx, "DELETE FROM secrets WHERE name=?", name)
	return err
}

// ---------- admin & security ----------

// AdminUser is a local administrator of the console.
type AdminUser struct {
	ID           int64
	Username     string
	PasswordHash string
}

// GetAdmin returns an admin by username.
func (s *Store) GetAdmin(ctx context.Context, username string) (*AdminUser, error) {
	var u AdminUser
	err := s.DB().QueryRowContext(ctx, "SELECT id,username,password_hash FROM admin_users WHERE username=?", username).Scan(&u.ID, &u.Username, &u.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

// AdminCount returns the number of admins.
func (s *Store) AdminCount(ctx context.Context) int {
	var n int
	s.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_users").Scan(&n)
	return n
}

// SetAdmin creates or updates an admin password hash.
func (s *Store) SetAdmin(ctx context.Context, username, hash string) error {
	_, err := s.DB().ExecContext(ctx, `INSERT INTO admin_users(username,password_hash,created_at) VALUES(?,?,?)
ON CONFLICT(username) DO UPDATE SET password_hash=excluded.password_hash`, username, hash, now())
	return err
}

// TouchAdminLogin records the last successful login.
func (s *Store) TouchAdminLogin(ctx context.Context, username string) {
	s.DB().ExecContext(ctx, "UPDATE admin_users SET last_login=? WHERE username=?", now(), username)
}

// AddLoginAttempt journals a login attempt.
func (s *Store) AddLoginAttempt(ctx context.Context, remote, user string, ok bool) {
	s.DB().ExecContext(ctx, "INSERT INTO login_attempts(ts,remote,username,success) VALUES(?,?,?,?)", now(), remote, user, b2i(ok))
}

// FailedLoginsSince counts failed attempts from remote since t.
func (s *Store) FailedLoginsSince(ctx context.Context, remote string, t time.Time) int {
	var n int
	s.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM login_attempts WHERE success=0 AND remote=? AND ts>=?", remote, unix(t)).Scan(&n)
	return n
}

// SecurityEvent is a suspicious access detected by the reverse proxy or the console.
type SecurityEvent struct {
	ID     int64     `json:"id"`
	TS     time.Time `json:"ts"`
	Remote string    `json:"remote"`
	Host   string    `json:"host"`
	Kind   string    `json:"kind"`
	Detail string    `json:"detail"`
}

// AddSecurityEvent records a security event.
func (s *Store) AddSecurityEvent(ctx context.Context, remote, host, kind, detail string) {
	s.DB().ExecContext(ctx, "INSERT INTO security_events(ts,remote,host,kind,detail) VALUES(?,?,?,?,?)", now(), remote, host, kind, detail)
}

// ListSecurityEvents returns security events.
func (s *Store) ListSecurityEvents(ctx context.Context, limit int) ([]*SecurityEvent, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT id,ts,remote,host,kind,detail FROM security_events ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*SecurityEvent
	for rows.Next() {
		var e SecurityEvent
		var t int64
		if err := rows.Scan(&e.ID, &t, &e.Remote, &e.Host, &e.Kind, &e.Detail); err != nil {
			return nil, err
		}
		e.TS = ts(t)
		out = append(out, &e)
	}
	return out, rows.Err()
}

// CountSecurityEventsSince counts events since t.
func (s *Store) CountSecurityEventsSince(ctx context.Context, t time.Time) int {
	var n int
	s.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM security_events WHERE ts>=?", unix(t)).Scan(&n)
	return n
}

// Prune deletes old journal rows (retention in days).
func (s *Store) Prune(ctx context.Context, days int) {
	limit := now() - int64(days)*86400
	for _, t := range []string{"events", "security_events", "login_attempts"} {
		s.DB().ExecContext(ctx, "DELETE FROM "+t+" WHERE ts<?", limit)
	}
}
