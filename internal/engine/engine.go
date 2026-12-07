// Package engine is the central engine of MARWA SERVER MANAGER. It wires every module
// (diagnostics, network, router, firewall, applications, DNS, SSL, proxy, backups, reports)
// and exposes high level operations to the console API and the monitoring service.
package engine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/helpmeniger/pos-wan/internal/apps"
	"github.com/helpmeniger/pos-wan/internal/backup"
	"github.com/helpmeniger/pos-wan/internal/diag"
	"github.com/helpmeniger/pos-wan/internal/dnsmgr"
	"github.com/helpmeniger/pos-wan/internal/external"
	"github.com/helpmeniger/pos-wan/internal/firewall"
	"github.com/helpmeniger/pos-wan/internal/logx"
	"github.com/helpmeniger/pos-wan/internal/nat"
	"github.com/helpmeniger/pos-wan/internal/netinfo"
	"github.com/helpmeniger/pos-wan/internal/notify"
	"github.com/helpmeniger/pos-wan/internal/paths"
	"github.com/helpmeniger/pos-wan/internal/ports"
	"github.com/helpmeniger/pos-wan/internal/proxy"
	"github.com/helpmeniger/pos-wan/internal/publicip"
	"github.com/helpmeniger/pos-wan/internal/secrets"
	"github.com/helpmeniger/pos-wan/internal/store"
	"github.com/helpmeniger/pos-wan/internal/sysexec"
	"github.com/helpmeniger/pos-wan/internal/sysinfo"
)

// Version of the application.
var Version = "1.0.0"

// Defaults are the default settings.
var Defaults = map[string]string{
	"proxy.http_port": "auto", "proxy.https_port": "auto", "proxy.hsts": "true",
	"acme.email": "", "acme.staging": "false",
	"external.checkhost": "true", "external.probe_url": "",
	"monitor.enabled": "true", "monitor.interval": "60",
	"monitor.auto_restart_services": "false", "monitor.auto_ddns": "true", "monitor.auto_renew_mappings": "true", "monitor.auto_cert": "true",
	"monitor.cpu_threshold": "90", "monitor.ram_threshold": "90", "monitor.disk_threshold": "90",
	"notify.desktop":      "true",
	"security.killswitch": "false", "security.rate_rps": "25", "security.ban_minutes": "30",
	"backup.retention_days": "30", "backup.daily": "true", "log.retention_days": "90",
	"admin.port": "8787", "network.restore_point": "true",
}

// Options configure the engine.
type Options struct {
	Layout   *paths.Layout
	Runner   sysexec.Runner
	Log      *logx.Logger
	ExePath  string
	NoListen bool // do not bind proxy ports (tests)
}

// Engine is the central engine.
type Engine struct {
	L        *paths.Layout
	Log      *logx.Logger
	Store    *store.Store
	Vault    *secrets.Vault
	R        sysexec.Runner
	Sys      *sysinfo.Collector
	Net      *netinfo.Collector
	Tester   *netinfo.Tester
	PublicIP *publicip.Detector
	Router   *nat.Router
	Ports    *ports.Scanner
	FW       *firewall.Manager
	Apps     *apps.Detector
	DNS      *dnsmgr.Checker
	DDNS     *dnsmgr.Updater
	Proxy    *proxy.Server
	Backup   *backup.Manager
	Notify   *notify.Notifier
	ExePath  string

	HTTPPort, HTTPSPort int
	noListen            bool

	// Checkers returns the external vantage points (overridable in tests).
	Checkers func(ctx context.Context) []external.Checker
	// TraceFn runs a traceroute (overridable in tests).
	TraceFn func(ctx context.Context) ([]string, error)

	mu       sync.RWMutex
	last     *diag.Snapshot
	opMu     sync.Mutex // serializes configuration changes
	started  time.Time
	stopOnce sync.Once
}

// New opens the database and builds every module.
func New(o Options) (*Engine, error) {
	if err := o.Layout.Ensure(); err != nil {
		return nil, err
	}
	st, err := store.Open(o.Layout.DBPath())
	if err != nil {
		return nil, err
	}
	o.Log.SetSink(st)
	prot, err := secrets.Default(filepath.Join(o.Layout.Config, "secret.key"))
	if err != nil {
		st.Close()
		return nil, err
	}
	e := &Engine{L: o.Layout, Log: o.Log, Store: st, Vault: &secrets.Vault{P: prot, B: st}, R: o.Runner, ExePath: o.ExePath, noListen: o.NoListen, started: time.Now()}
	e.Sys = &sysinfo.Collector{R: o.Runner}
	e.Net = &netinfo.Collector{R: o.Runner}
	e.Tester = netinfo.NewTester(o.Runner)
	e.PublicIP = publicip.New()
	e.Router = nat.NewRouter(o.Runner)
	e.Ports = &ports.Scanner{R: o.Runner}
	e.FW = &firewall.Manager{R: o.Runner}
	e.Apps = &apps.Detector{}
	e.DNS = dnsmgr.NewChecker()
	e.DDNS = dnsmgr.NewUpdater()
	e.Notify = &notify.Notifier{Store: st, Log: o.Log, R: o.Runner, Desktop: func() bool { return e.Bool("notify.desktop") }}
	e.Backup = &backup.Manager{Dir: o.Layout.Backups, Store: st, Firewall: e.FW, Net: e.Net, Sys: e.Sys, Log: o.Log}
	e.Checkers = e.defaultCheckers
	e.TraceFn = func(ctx context.Context) ([]string, error) { return nat.Trace(ctx, o.Runner) }
	ctx := context.Background()
	if e.Setting("probe.token") == "" {
		st.SetSetting(ctx, "probe.token", randHex(16))
	}
	e.choosePorts()
	e.Proxy = proxy.New(proxy.Config{
		HTTPAddr: fmt.Sprintf(":%d", e.HTTPPort), HTTPSAddr: fmt.Sprintf(":%d", e.HTTPSPort),
		CacheDir: o.Layout.ACMECache(), CustomDir: o.Layout.CustomCerts(), Email: e.Setting("acme.email"),
		Staging: e.Bool("acme.staging"), HSTS: e.Bool("proxy.hsts"), ProbeToken: e.Setting("probe.token"),
	}, &proxy.DailyAccessLog{Dir: o.Layout.Logs})
	e.Proxy.Sink = e
	e.Proxy.Suspend(e.Bool("security.killswitch"))
	e.applyGuardSettings()
	if err := e.ReloadRoutes(ctx); err != nil {
		o.Log.Error("proxy", "Chargement des routes impossible", "erreur", err)
	}
	if d, err := st.LatestDiagnostic(ctx, ""); err == nil {
		var snap diag.Snapshot
		if json.Unmarshal([]byte(d.Data), &snap) == nil {
			e.last = &snap
		}
	}
	return e, nil
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Setting returns a setting (with default).
func (e *Engine) Setting(k string) string {
	return e.Store.GetSetting(context.Background(), k, Defaults[k])
}

// Bool returns a boolean setting.
func (e *Engine) Bool(k string) bool { return e.Setting(k) == "true" }

// Int returns an integer setting.
func (e *Engine) Int(k string, def int) int {
	if v, err := strconv.Atoi(e.Setting(k)); err == nil {
		return v
	}
	return def
}

func (e *Engine) choosePorts() {
	pick := func(key string, std, alt int) int {
		v := e.Setting(key)
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n < 65536 {
			return n
		}
		if e.noListen || ports.IsFree(std) {
			return std
		}
		return alt
	}
	e.HTTPPort = pick("proxy.http_port", 80, 8880)
	e.HTTPSPort = pick("proxy.https_port", 443, 8443)
}

func (e *Engine) applyGuardSettings() {
	g := e.Proxy.Guard
	if v := e.Int("security.rate_rps", 25); v > 0 {
		g.RPS = float64(v)
		g.Burst = float64(v * 4)
	}
	if v := e.Int("security.ban_minutes", 30); v > 0 {
		g.BanDuration = time.Duration(v) * time.Minute
	}
}

// SecurityEvent implements proxy.SecuritySink.
func (e *Engine) SecurityEvent(remote, host, kind, detail string) {
	ctx := context.Background()
	e.Store.AddSecurityEvent(ctx, remote, host, kind, detail)
	if kind == "ip_bannie" {
		e.Notify.Notify(ctx, "warning", "Adresse IP bannie temporairement", fmt.Sprintf("%s sur %s : %s", remote, host, detail))
	}
}

// Start starts the reverse proxy.
func (e *Engine) Start(ctx context.Context) {
	if !e.noListen {
		if err := e.Proxy.Start(); err != nil {
			e.Log.Error("proxy", "Démarrage partiel du reverse proxy", "erreur", err)
		} else {
			e.Log.Info("proxy", "Reverse proxy démarré", "http", e.HTTPPort, "https", e.HTTPSPort)
		}
	}
	e.Store.SetSetting(ctx, "proxy.effective_ports", fmt.Sprintf("%d,%d", e.HTTPPort, e.HTTPSPort))
}

// Close stops everything.
func (e *Engine) Close() {
	e.stopOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		e.Proxy.Close(ctx)
		e.Store.Close()
	})
}

// ReloadRoutes rebuilds the proxy routing table from the database.
func (e *Engine) ReloadRoutes(ctx context.Context) error {
	list, err := e.Store.ListApps(ctx)
	if err != nil {
		return err
	}
	var rs []*proxy.Route
	for _, a := range list {
		if a.PublicHost == "" {
			continue
		}
		r, err := proxy.NewRoute(a.ID, a.Name, a.PublicHost, a.LocalURL, a.Enabled, a.PreserveHost, a.RewriteBody, a.BlockedPaths)
		if err != nil {
			e.Log.Warn("proxy", "Route ignorée", "application", a.Name, "erreur", err)
			continue
		}
		rs = append(rs, r)
	}
	e.Proxy.SetRoutes(rs)
	return nil
}

// Last returns the last snapshot (may be nil).
func (e *Engine) Last() *diag.Snapshot {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.last
}

func (e *Engine) setLast(s *diag.Snapshot) {
	e.mu.Lock()
	e.last = s
	e.mu.Unlock()
}

// op records an audited operation.
func (e *Engine) op(ctx context.Context, actor, category, action, target string, err error, details string, rollback any) int64 {
	status := "succès"
	if err != nil {
		status = "échec"
		if details != "" {
			details += " — "
		}
		details += err.Error()
	}
	rb := ""
	if rollback != nil && err == nil {
		b, _ := json.Marshal(rollback)
		rb = string(b)
	}
	id, _ := e.Store.AddOperation(ctx, &store.Operation{Actor: actor, Category: category, Action: action, Target: target, Status: status, Details: details, Rollback: rb})
	lvl := "info"
	if err != nil {
		lvl = "error"
	}
	e.Log.Log(lvl, category, action+" "+target+" : "+status, "details", details)
	return id
}

// IsWindows reports whether configuration actions are possible on this platform.
func IsWindows() bool { return runtime.GOOS == "windows" }

// ErrNotWindows is returned for configuration actions on other platforms.
var ErrNotWindows = errors.New("cette opération modifie la configuration Windows et n'est possible que sur le serveur Windows")

func (e *Engine) defaultCheckers(ctx context.Context) []external.Checker {
	var cs []external.Checker
	if u := e.Setting("external.probe_url"); u != "" {
		tok, _ := e.Vault.Get(ctx, "external.probe_token")
		cs = append(cs, &external.ProbeClient{URL: u, Token: string(tok)})
	}
	if e.Bool("external.checkhost") {
		cs = append(cs, external.NewCheckHost())
	}
	return cs
}

// ProbePath is the path answered by the proxy for reachability tests.
func (e *Engine) ProbePath() string { return "/.well-known/marwa-probe/" + e.Setting("probe.token") }

// Uptime returns how long the engine has been running.
func (e *Engine) Uptime() time.Duration { return time.Since(e.started) }

// SetKillSwitch activates/deactivates the emergency stop of all publications.
func (e *Engine) SetKillSwitch(ctx context.Context, on bool, actor string) error {
	err := e.Store.SetSetting(ctx, "security.killswitch", strconv.FormatBool(on))
	if err == nil {
		e.Proxy.Suspend(on)
	}
	action := "Désactivation de l'arrêt d'urgence"
	if on {
		action = "Arrêt d'urgence de toutes les publications"
		e.Notify.Notify(ctx, "warning", "Publications suspendues", "L'arrêt d'urgence a été activé par "+actor)
	}
	e.op(ctx, actor, "sécurité", action, "toutes les applications", err, "", nil)
	return err
}

// SaveSettings validates and stores settings.
func (e *Engine) SaveSettings(ctx context.Context, in map[string]string, actor string) error {
	var changed []string
	for k, v := range in {
		if _, ok := Defaults[k]; !ok {
			return fmt.Errorf("paramètre inconnu %q", k)
		}
		v = strings.TrimSpace(v)
		switch k {
		case "proxy.http_port", "proxy.https_port":
			if v != "auto" {
				if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 65535 {
					return fmt.Errorf("%s : port invalide", k)
				}
			}
		case "external.probe_url":
			if v != "" && !strings.HasPrefix(v, "https://") && !strings.HasPrefix(v, "http://") {
				return fmt.Errorf("adresse de la sonde invalide")
			}
		case "acme.email":
			if v != "" && !strings.Contains(v, "@") {
				return fmt.Errorf("adresse e-mail invalide")
			}
		case "security.killswitch":
			continue // via SetKillSwitch only
		default:
			if strings.HasPrefix(Defaults[k], "t") || strings.HasPrefix(Defaults[k], "f") {
				if v != "true" && v != "false" {
					return fmt.Errorf("%s : valeur booléenne attendue", k)
				}
			} else if _, err := strconv.Atoi(Defaults[k]); err == nil {
				if n, err := strconv.Atoi(v); err != nil || n < 0 {
					return fmt.Errorf("%s : nombre attendu", k)
				}
			}
		}
		if err := e.Store.SetSetting(ctx, k, v); err != nil {
			return err
		}
		changed = append(changed, k+"="+v)
	}
	e.applyGuardSettings()
	e.op(ctx, actor, "paramètres", "Modification des paramètres", "", nil, strings.Join(changed, ", "), nil)
	return nil
}

// Settings returns all settings with defaults.
func (e *Engine) Settings(ctx context.Context) map[string]string {
	out := map[string]string{}
	for k, v := range Defaults {
		out[k] = v
	}
	if s, err := e.Store.AllSettings(ctx); err == nil {
		for k, v := range s {
			if _, ok := Defaults[k]; ok {
				out[k] = v
			}
		}
	}
	_, err := e.Vault.Get(ctx, "external.probe_token")
	out["external.probe_token_set"] = strconv.FormatBool(err == nil)
	out["proxy.effective_ports"] = fmt.Sprintf("%d,%d", e.HTTPPort, e.HTTPSPort)
	return out
}

// SetProbeToken stores the token of the external probe (encrypted).
func (e *Engine) SetProbeToken(ctx context.Context, token, actor string) error {
	var err error
	if token == "" {
		err = e.Vault.Delete(ctx, "external.probe_token")
	} else {
		err = e.Vault.Put(ctx, "external.probe_token", []byte(token))
	}
	e.op(ctx, actor, "paramètres", "Jeton de la sonde extérieure modifié", "", err, "", nil)
	return err
}

// SecureDirectories restricts sensitive folders to Administrators and SYSTEM (Windows ACL).
func (e *Engine) SecureDirectories(ctx context.Context) {
	if !IsWindows() {
		return
	}
	for _, d := range e.L.Sensitive() {
		_, err := e.R.Run(ctx, "icacls", d, "/inheritance:r", "/grant:r", "*S-1-5-32-544:(OI)(CI)F", "*S-1-5-18:(OI)(CI)F")
		if err != nil {
			e.Log.Warn("sécurité", "Restriction des droits impossible", "dossier", d, "erreur", err)
		}
	}
}

// LogFiles returns log files.
func (e *Engine) LogFiles() []string {
	files, _ := filepath.Glob(filepath.Join(e.L.Logs, "*.log"))
	return files
}

// Report directory helper.
func (e *Engine) reportPath(id int64) string {
	return filepath.Join(e.L.Reports, fmt.Sprintf("rapport-%s-%d.pdf", time.Now().Format("20060102-150405"), id))
}

func fileSize(p string) int64 {
	if st, err := os.Stat(p); err == nil {
		return st.Size()
	}
	return 0
}
