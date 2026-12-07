package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// ---------- settings ----------

// GetSetting returns a setting or def when absent.
func (s *Store) GetSetting(ctx context.Context, key, def string) string {
	var v string
	if err := s.DB().QueryRowContext(ctx, "SELECT value FROM settings WHERE key=?", key).Scan(&v); err != nil {
		return def
	}
	return v
}

// SetSetting writes a setting.
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.DB().ExecContext(ctx, `INSERT INTO settings(key,value,updated_at) VALUES(?,?,?)
ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at`, key, value, now())
	return err
}

// AllSettings returns every setting.
func (s *Store) AllSettings(ctx context.Context) (map[string]string, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT key,value FROM settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// ---------- applications ----------

// Application is a hosted application published (or publishable) by the manager.
type Application struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Folder         string    `json:"folder"`
	LocalURL       string    `json:"local_url"`
	LocalPort      int       `json:"local_port"`
	AppType        string    `json:"app_type"`
	Technology     string    `json:"technology"`
	DatabaseKind   string    `json:"database_kind"`
	DatabaseHost   string    `json:"database_host"`
	DatabasePort   int       `json:"database_port"`
	PublicHost     string    `json:"public_host"`
	Enabled        bool      `json:"enabled"`
	HTTPS          bool      `json:"https"`
	PreserveHost   bool      `json:"preserve_host"`
	RewriteBody    bool      `json:"rewrite_body"`
	BlockedPaths   string    `json:"blocked_paths"`
	HealthPath     string    `json:"health_path"`
	WindowsService string    `json:"windows_service"`
	Notes          string    `json:"notes"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

const appCols = `id,name,folder,local_url,local_port,app_type,technology,database_kind,database_host,database_port,
public_host,enabled,https,preserve_host,rewrite_body,blocked_paths,health_path,windows_service,notes,created_at,updated_at`

func scanApp(sc interface{ Scan(...any) error }) (*Application, error) {
	var a Application
	var en, https, ph, rb int
	var c, u int64
	err := sc.Scan(&a.ID, &a.Name, &a.Folder, &a.LocalURL, &a.LocalPort, &a.AppType, &a.Technology, &a.DatabaseKind,
		&a.DatabaseHost, &a.DatabasePort, &a.PublicHost, &en, &https, &ph, &rb, &a.BlockedPaths, &a.HealthPath,
		&a.WindowsService, &a.Notes, &c, &u)
	if err != nil {
		return nil, err
	}
	a.Enabled, a.HTTPS, a.PreserveHost, a.RewriteBody = en == 1, https == 1, ph == 1, rb == 1
	a.CreatedAt, a.UpdatedAt = ts(c), ts(u)
	return &a, nil
}

// ListApps returns all applications.
func (s *Store) ListApps(ctx context.Context) ([]*Application, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT "+appCols+" FROM applications ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Application
	for rows.Next() {
		a, err := scanApp(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// GetApp returns one application.
func (s *Store) GetApp(ctx context.Context, id int64) (*Application, error) {
	a, err := scanApp(s.DB().QueryRowContext(ctx, "SELECT "+appCols+" FROM applications WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return a, err
}

// SaveApp inserts or updates an application.
func (s *Store) SaveApp(ctx context.Context, a *Application) error {
	a.PublicHost = strings.ToLower(strings.TrimSpace(a.PublicHost))
	t := now()
	if a.ID == 0 {
		res, err := s.DB().ExecContext(ctx, `INSERT INTO applications(name,folder,local_url,local_port,app_type,technology,
database_kind,database_host,database_port,public_host,enabled,https,preserve_host,rewrite_body,blocked_paths,health_path,
windows_service,notes,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			a.Name, a.Folder, a.LocalURL, a.LocalPort, a.AppType, a.Technology, a.DatabaseKind, a.DatabaseHost, a.DatabasePort,
			a.PublicHost, b2i(a.Enabled), b2i(a.HTTPS), b2i(a.PreserveHost), b2i(a.RewriteBody), a.BlockedPaths, a.HealthPath,
			a.WindowsService, a.Notes, t, t)
		if err != nil {
			return err
		}
		a.ID, _ = res.LastInsertId()
		a.CreatedAt, a.UpdatedAt = ts(t), ts(t)
		return nil
	}
	res, err := s.DB().ExecContext(ctx, `UPDATE applications SET name=?,folder=?,local_url=?,local_port=?,app_type=?,technology=?,
database_kind=?,database_host=?,database_port=?,public_host=?,enabled=?,https=?,preserve_host=?,rewrite_body=?,blocked_paths=?,
health_path=?,windows_service=?,notes=?,updated_at=? WHERE id=?`,
		a.Name, a.Folder, a.LocalURL, a.LocalPort, a.AppType, a.Technology, a.DatabaseKind, a.DatabaseHost, a.DatabasePort,
		a.PublicHost, b2i(a.Enabled), b2i(a.HTTPS), b2i(a.PreserveHost), b2i(a.RewriteBody), a.BlockedPaths, a.HealthPath,
		a.WindowsService, a.Notes, t, a.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	a.UpdatedAt = ts(t)
	return nil
}

// DeleteApp removes an application record (never touches the application files or its database).
func (s *Store) DeleteApp(ctx context.Context, id int64) error {
	_, err := s.DB().ExecContext(ctx, "DELETE FROM applications WHERE id=?", id)
	return err
}

// ---------- domains ----------

// Domain is a public domain or sub-domain managed by the manager.
type Domain struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	DDNSProvider string    `json:"ddns_provider"`
	DDNSConfig   string    `json:"ddns_config"`
	DDNSSecret   string    `json:"-"` // name of the encrypted secret
	HasSecret    bool      `json:"has_secret"`
	DDNSEnabled  bool      `json:"ddns_enabled"`
	LastIP       string    `json:"last_ip"`
	LastCheck    time.Time `json:"last_check"`
	Status       string    `json:"status"`
	StatusDetail string    `json:"status_detail"`
	CreatedAt    time.Time `json:"created_at"`
}

const domCols = "id,name,ddns_provider,ddns_config,ddns_secret,ddns_enabled,last_ip,last_check,status,status_detail,created_at"

func scanDomain(sc interface{ Scan(...any) error }) (*Domain, error) {
	var d Domain
	var en int
	var lc, c int64
	if err := sc.Scan(&d.ID, &d.Name, &d.DDNSProvider, &d.DDNSConfig, &d.DDNSSecret, &en, &d.LastIP, &lc, &d.Status, &d.StatusDetail, &c); err != nil {
		return nil, err
	}
	d.DDNSEnabled, d.LastCheck, d.CreatedAt, d.HasSecret = en == 1, ts(lc), ts(c), d.DDNSSecret != ""
	return &d, nil
}

// ListDomains returns all domains.
func (s *Store) ListDomains(ctx context.Context) ([]*Domain, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT "+domCols+" FROM domains ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Domain
	for rows.Next() {
		d, err := scanDomain(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// GetDomain returns one domain.
func (s *Store) GetDomain(ctx context.Context, id int64) (*Domain, error) {
	d, err := scanDomain(s.DB().QueryRowContext(ctx, "SELECT "+domCols+" FROM domains WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return d, err
}

// SaveDomain inserts or updates a domain.
func (s *Store) SaveDomain(ctx context.Context, d *Domain) error {
	d.Name = strings.ToLower(strings.TrimSpace(d.Name))
	if d.DDNSConfig == "" {
		d.DDNSConfig = "{}"
	}
	if d.Status == "" {
		d.Status = "unknown"
	}
	if d.ID == 0 {
		res, err := s.DB().ExecContext(ctx, `INSERT INTO domains(name,ddns_provider,ddns_config,ddns_secret,ddns_enabled,last_ip,last_check,status,status_detail,created_at)
VALUES(?,?,?,?,?,?,?,?,?,?)`, d.Name, d.DDNSProvider, d.DDNSConfig, d.DDNSSecret, b2i(d.DDNSEnabled), d.LastIP, unix(d.LastCheck), d.Status, d.StatusDetail, now())
		if err != nil {
			return err
		}
		d.ID, _ = res.LastInsertId()
		return nil
	}
	_, err := s.DB().ExecContext(ctx, `UPDATE domains SET name=?,ddns_provider=?,ddns_config=?,ddns_secret=?,ddns_enabled=?,last_ip=?,last_check=?,status=?,status_detail=? WHERE id=?`,
		d.Name, d.DDNSProvider, d.DDNSConfig, d.DDNSSecret, b2i(d.DDNSEnabled), d.LastIP, unix(d.LastCheck), d.Status, d.StatusDetail, d.ID)
	return err
}

// DeleteDomain removes a domain.
func (s *Store) DeleteDomain(ctx context.Context, id int64) error {
	_, err := s.DB().ExecContext(ctx, "DELETE FROM domains WHERE id=?", id)
	return err
}

// ---------- ports ----------

// PortRule is a port configured by the manager (firewall and/or router).
type PortRule struct {
	ID           int64     `json:"id"`
	Port         int       `json:"port"`
	Protocol     string    `json:"protocol"`
	ExternalPort int       `json:"external_port"`
	Purpose      string    `json:"purpose"`
	FirewallRule string    `json:"firewall_rule"`
	RouterMethod string    `json:"router_method"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// UpsertPort records a configured port.
func (s *Store) UpsertPort(ctx context.Context, p *PortRule) error {
	if p.Protocol == "" {
		p.Protocol = "TCP"
	}
	_, err := s.DB().ExecContext(ctx, `INSERT INTO ports(port,protocol,external_port,purpose,firewall_rule,router_method,status,created_at)
VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(port,protocol) DO UPDATE SET
external_port=CASE WHEN excluded.external_port<>0 THEN excluded.external_port ELSE ports.external_port END,
purpose=CASE WHEN excluded.purpose<>'' THEN excluded.purpose ELSE ports.purpose END,
firewall_rule=CASE WHEN excluded.firewall_rule<>'' THEN excluded.firewall_rule ELSE ports.firewall_rule END,
router_method=CASE WHEN excluded.router_method<>'' THEN excluded.router_method ELSE ports.router_method END,
status=excluded.status`, p.Port, p.Protocol, p.ExternalPort, p.Purpose, p.FirewallRule, p.RouterMethod, p.Status, now())
	return err
}

// ClearPortField resets the firewall or router part of a port record.
func (s *Store) ClearPortField(ctx context.Context, port int, field string) error {
	if field != "firewall_rule" && field != "router_method" {
		return errors.New("champ invalide")
	}
	_, err := s.DB().ExecContext(ctx, "UPDATE ports SET "+field+"='' WHERE port=?", port)
	if err != nil {
		return err
	}
	_, err = s.DB().ExecContext(ctx, "DELETE FROM ports WHERE firewall_rule='' AND router_method=''")
	return err
}

// ListPorts returns configured ports.
func (s *Store) ListPorts(ctx context.Context) ([]*PortRule, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT id,port,protocol,external_port,purpose,firewall_rule,router_method,status,created_at FROM ports ORDER BY port")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*PortRule
	for rows.Next() {
		var p PortRule
		var c int64
		if err := rows.Scan(&p.ID, &p.Port, &p.Protocol, &p.ExternalPort, &p.Purpose, &p.FirewallRule, &p.RouterMethod, &p.Status, &c); err != nil {
			return nil, err
		}
		p.CreatedAt = ts(c)
		out = append(out, &p)
	}
	return out, rows.Err()
}

// ---------- certificates ----------

// CertRecord is the last known state of a certificate.
type CertRecord struct {
	Domain    string    `json:"domain"`
	Issuer    string    `json:"issuer"`
	NotBefore time.Time `json:"not_before"`
	NotAfter  time.Time `json:"not_after"`
	Source    string    `json:"source"`
	Status    string    `json:"status"`
	Detail    string    `json:"detail"`
	LastCheck time.Time `json:"last_check"`
}

// SaveCert stores the state of a certificate.
func (s *Store) SaveCert(ctx context.Context, c *CertRecord) error {
	_, err := s.DB().ExecContext(ctx, `INSERT INTO certificates(domain,issuer,not_before,not_after,source,status,detail,last_check)
VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(domain) DO UPDATE SET issuer=excluded.issuer,not_before=excluded.not_before,
not_after=excluded.not_after,source=excluded.source,status=excluded.status,detail=excluded.detail,last_check=excluded.last_check`,
		c.Domain, c.Issuer, unix(c.NotBefore), unix(c.NotAfter), c.Source, c.Status, c.Detail, now())
	return err
}

// ListCerts returns certificate states.
func (s *Store) ListCerts(ctx context.Context) ([]*CertRecord, error) {
	rows, err := s.DB().QueryContext(ctx, "SELECT domain,issuer,not_before,not_after,source,status,detail,last_check FROM certificates ORDER BY domain")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*CertRecord
	for rows.Next() {
		var c CertRecord
		var nb, na, lc int64
		if err := rows.Scan(&c.Domain, &c.Issuer, &nb, &na, &c.Source, &c.Status, &c.Detail, &lc); err != nil {
			return nil, err
		}
		c.NotBefore, c.NotAfter, c.LastCheck = ts(nb), ts(na), ts(lc)
		out = append(out, &c)
	}
	return out, rows.Err()
}
