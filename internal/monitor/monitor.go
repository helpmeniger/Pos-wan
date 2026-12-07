// Package monitor is the permanent surveillance loop run by the Windows service:
// Internet connection, public IP, web services, applications, databases, certificates,
// resources, system errors and suspicious logons. Anomalies are logged, notified and,
// when the administrator pre-authorized it, repaired; recovery is verified afterwards.
package monitor

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/helpmeniger/pos-wan/internal/dbcheck"
	"github.com/helpmeniger/pos-wan/internal/engine"
	"github.com/helpmeniger/pos-wan/internal/ports"
	"github.com/helpmeniger/pos-wan/internal/store"
)

// CheckState is the current state of one monitored item.
type CheckState struct {
	Name    string    `json:"name"`
	Status  string    `json:"status"` // ok, warning, error
	Message string    `json:"message"`
	Since   time.Time `json:"since"`
	Checked time.Time `json:"checked"`
}

// Monitor runs periodic checks.
type Monitor struct {
	E      *engine.Engine
	mu     sync.Mutex
	states map[string]*CheckState
	tick   int
	last   time.Time
	// For tests.
	SkipPublicIP bool
}

// New creates a monitor.
func New(e *engine.Engine) *Monitor { return &Monitor{E: e, states: map[string]*CheckState{}} }

// States returns the current states.
func (m *Monitor) States() []*CheckState {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*CheckState
	for _, s := range m.states {
		c := *s
		out = append(out, &c)
	}
	return out
}

// LastRun returns the time of the last cycle.
func (m *Monitor) LastRun() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.last
}

// set records a state; returns true when the status changed (transition).
func (m *Monitor) set(ctx context.Context, name, status, msg string) bool {
	m.mu.Lock()
	s, ok := m.states[name]
	now := time.Now()
	changed := !ok || s.Status != status
	if !ok {
		s = &CheckState{Name: name}
		m.states[name] = s
	}
	if changed {
		s.Since = now
	}
	s.Status, s.Message, s.Checked = status, msg, now
	m.mu.Unlock()
	if changed {
		lvl := map[string]string{"ok": "info", "warning": "warn", "error": "error"}[status]
		if ok || status != "ok" {
			m.E.Log.Log(lvl, "surveillance", name+" : "+msg)
		}
		switch {
		case status == "error":
			m.E.Notify.Notify(ctx, "critical", name, msg)
		case status == "warning":
			m.E.Notify.Notify(ctx, "warning", name, msg)
		case ok && status == "ok":
			m.E.Notify.Notify(ctx, "info", name+" rétabli", msg)
		}
	}
	return changed
}

// Run loops until ctx is cancelled.
func (m *Monitor) Run(ctx context.Context) {
	m.E.Log.Info("surveillance", "Service de surveillance démarré")
	for {
		interval := time.Duration(m.E.Int("monitor.interval", 60)) * time.Second
		if interval < 15*time.Second {
			interval = 15 * time.Second
		}
		if m.E.Bool("monitor.enabled") {
			m.Cycle(ctx)
		}
		select {
		case <-ctx.Done():
			m.E.Log.Info("surveillance", "Service de surveillance arrêté")
			return
		case <-time.After(interval):
		}
	}
}

// Cycle performs one monitoring cycle.
func (m *Monitor) Cycle(ctx context.Context) {
	e := m.E
	m.mu.Lock()
	m.tick++
	tick := m.tick
	m.last = time.Now()
	m.mu.Unlock()
	cctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	// Internet connection.
	c := e.Tester.Test(cctx, "", false)
	if c.Online {
		m.set(cctx, "Connexion Internet", "ok", fmt.Sprintf("latence %.0f ms", c.LatencyMs))
	} else {
		m.set(cctx, "Connexion Internet", "error", "Perte de connexion Internet : "+strings.Join(c.Errors, " ; "))
	}

	// Public IP (every 5 cycles) and DDNS.
	if c.Online && !m.SkipPublicIP && (tick%5 == 1) {
		m.checkPublicIP(cctx)
	}

	// Reverse proxy.
	ps := e.Proxy.Status()
	apps, _ := e.Store.ListApps(cctx)
	published := 0
	for _, a := range apps {
		if a.Enabled {
			published++
		}
	}
	if published > 0 {
		if ps.Running && ps.HTTPError == "" && ps.HTTPSError == "" {
			m.set(cctx, "Reverse proxy", "ok", fmt.Sprintf("%d requêtes, %d bloquées", ps.Requests, ps.Blocked))
		} else {
			m.set(cctx, "Reverse proxy", "error", "Reverse proxy en erreur : "+ps.HTTPError+" "+ps.HTTPSError)
			if err := e.Proxy.Start(); err == nil {
				m.set(cctx, "Reverse proxy", "ok", "redémarré automatiquement")
			}
		}
	}

	// Applications and databases.
	for _, a := range apps {
		m.checkApp(cctx, a)
	}

	// Resources (every cycle) and certificates / events / mappings (every 30 cycles ≈ 30 min).
	m.checkResources(cctx)
	if tick%30 == 1 {
		m.checkCerts(cctx, apps)
		m.checkEvents(cctx)
		if e.Bool("monitor.auto_renew_mappings") {
			if err := e.RenewMappings(cctx); err != nil {
				m.set(cctx, "Redirections du routeur", "warning", "Renouvellement impossible : "+err.Error())
			}
		}
	}
	if tick%1440 == 1 {
		m.daily(cctx)
	}
}

func (m *Monitor) checkPublicIP(ctx context.Context) {
	e := m.E
	r := e.PublicIP.Detect(ctx)
	if r.IPv4 == "" {
		m.set(ctx, "Adresse IP publique", "warning", "adresse publique non détectée")
		return
	}
	changed, prev, _ := e.Store.RecordIP(ctx, r.IPv4, r.IPv6)
	if !changed {
		m.set(ctx, "Adresse IP publique", "ok", r.IPv4)
		return
	}
	msg := fmt.Sprintf("L'adresse IP publique a changé : %s → %s", prev.IPv4, r.IPv4)
	e.Notify.Notify(ctx, "warning", "Changement d'adresse IP publique", msg)
	e.Log.Warn("surveillance", msg)
	if !e.Bool("monitor.auto_ddns") {
		m.set(ctx, "Adresse IP publique", "warning", msg+" — mise à jour DNS automatique désactivée")
		return
	}
	doms, _ := e.Store.ListDomains(ctx)
	var failed []string
	updated := 0
	for _, d := range doms {
		if !d.DDNSEnabled {
			continue
		}
		if _, err := e.UpdateDDNS(ctx, d.ID, "surveillance"); err != nil {
			failed = append(failed, d.Name+": "+err.Error())
		} else {
			updated++
		}
	}
	switch {
	case len(failed) > 0:
		m.set(ctx, "Adresse IP publique", "error", msg+" — échec de la mise à jour DNS : "+strings.Join(failed, " ; "))
	case updated == 0:
		m.set(ctx, "Adresse IP publique", "warning", msg+" — aucun DNS dynamique configuré : vérifiez vos enregistrements DNS")
	default:
		m.set(ctx, "Adresse IP publique", "ok", fmt.Sprintf("%s — %d DNS dynamique(s) mis à jour", msg, updated))
	}
}

func (m *Monitor) checkApp(ctx context.Context, a *store.Application) {
	name := "Application " + a.Name
	p := ports.ProbeHTTP(ctx, a.LocalURL, "", 10*time.Second)
	if p.OK() {
		m.set(ctx, name, "ok", fmt.Sprintf("HTTP %d en %.0f ms", p.StatusCode, p.LatencyMs))
	} else {
		detail := p.Error
		if detail == "" {
			detail = fmt.Sprintf("HTTP %d", p.StatusCode)
		}
		m.set(ctx, name, "error", "Application indisponible : "+detail)
		if a.WindowsService != "" && p.Error != "" {
			m.repairService(ctx, name, a.WindowsService, func() bool {
				return ports.ProbeHTTP(ctx, a.LocalURL, "", 10*time.Second).OK()
			})
		}
	}
	if a.DatabaseKind != "" && a.DatabaseKind != "sqlite" {
		dn := "Base de données de " + a.Name
		r := dbcheck.Check(ctx, a.DatabaseKind, a.DatabaseHost, a.DatabasePort)
		if r.Reachable && r.Error == "" {
			m.set(ctx, dn, "ok", r.Flavor+" "+r.Version)
		} else {
			m.set(ctx, dn, "error", "Base de données inaccessible : "+r.Error)
		}
	}
}

// repairService restarts a stopped service only when pre-authorized, then verifies recovery.
func (m *Monitor) repairService(ctx context.Context, name, svc string, verify func() bool) {
	e := m.E
	if !e.Bool("monitor.auto_restart_services") || !engine.IsWindows() {
		return
	}
	st, err := e.Sys.ServiceStatus(ctx, svc)
	if err != nil || strings.EqualFold(st, "Running") || st == "" {
		return
	}
	err = e.ExecuteFix(ctx, "service.start:"+svc, "surveillance", nil)
	if err != nil {
		m.set(ctx, name, "error", "Réparation automatique échouée : "+err.Error())
		return
	}
	time.Sleep(5 * time.Second)
	if verify() {
		m.set(ctx, name, "ok", "rétabli après redémarrage automatique du service "+svc+" (vérifié)")
	} else {
		m.set(ctx, name, "error", "service "+svc+" redémarré mais l'application ne répond toujours pas")
	}
}

func (m *Monitor) checkResources(ctx context.Context) {
	e := m.E
	u, err := e.Sys.SampleUsage(ctx)
	if err != nil {
		return
	}
	e.Store.AddMetric(ctx, store.Metric{CPU: u.CPU, RAM: u.RAMPct, Disk: u.DiskPct})
	check := func(name string, v float64, key string) {
		th := float64(e.Int(key, 90))
		if v >= th {
			m.set(ctx, name, "warning", fmt.Sprintf("%.0f %% (seuil %.0f %%)", v, th))
		} else {
			m.set(ctx, name, "ok", fmt.Sprintf("%.0f %%", v))
		}
	}
	check("Processeur", u.CPU, "monitor.cpu_threshold")
	check("Mémoire vive", u.RAMPct, "monitor.ram_threshold")
	check("Espace disque système", u.DiskPct, "monitor.disk_threshold")
}

func (m *Monitor) checkCerts(ctx context.Context, apps []*store.Application) {
	e := m.E
	for _, a := range apps {
		if !a.Enabled || a.PublicHost == "" {
			continue
		}
		name := "Certificat " + a.PublicHost
		if !e.Proxy.HasCertificate(a.PublicHost) {
			if e.Bool("monitor.auto_cert") {
				if err := e.ObtainCertificate(ctx, a.PublicHost, "surveillance"); err != nil {
					m.set(ctx, name, "error", "Aucun certificat : "+err.Error())
					continue
				}
			} else {
				m.set(ctx, name, "error", "Aucun certificat HTTPS")
				continue
			}
		}
		info := e.InspectCertificate(ctx, a.PublicHost)
		switch info.Status {
		case "valid":
			m.set(ctx, name, "ok", fmt.Sprintf("valide, %d jours restants", info.DaysLeft))
		case "expiring":
			m.set(ctx, name, "warning", fmt.Sprintf("expire dans %d jours", info.DaysLeft))
		default:
			m.set(ctx, name, "error", "certificat "+info.Status+" "+info.Error)
		}
	}
}

func (m *Monitor) checkEvents(ctx context.Context) {
	e := m.E
	if !engine.IsWindows() {
		return
	}
	ev, err := e.Sys.RecentEvents(ctx, time.Now().Add(-30*time.Minute))
	if err != nil {
		return
	}
	if ev.SystemErrors > 20 {
		m.set(ctx, "Erreurs système", "warning", fmt.Sprintf("%d erreurs critiques dans le journal Système (30 min)", ev.SystemErrors))
	} else {
		m.set(ctx, "Erreurs système", "ok", fmt.Sprintf("%d erreur(s) (30 min)", ev.SystemErrors))
	}
	if ev.FailedLogons > 30 {
		m.set(ctx, "Tentatives de connexion Windows", "warning", fmt.Sprintf("%d échecs d'ouverture de session (30 min) : possible attaque par force brute", ev.FailedLogons))
	} else {
		m.set(ctx, "Tentatives de connexion Windows", "ok", fmt.Sprintf("%d échec(s) (30 min)", ev.FailedLogons))
	}
	if n := e.Store.CountSecurityEventsSince(ctx, time.Now().Add(-30*time.Minute)); n > 50 {
		m.set(ctx, "Accès suspects (reverse proxy)", "warning", fmt.Sprintf("%d événements de sécurité en 30 min", n))
	} else {
		m.set(ctx, "Accès suspects (reverse proxy)", "ok", fmt.Sprintf("%d événement(s) (30 min)", n))
	}
}

func (m *Monitor) daily(ctx context.Context) {
	e := m.E
	if e.Bool("backup.daily") {
		if _, _, err := e.Backup.Create(ctx, "automatique", "sauvegarde quotidienne"); err != nil {
			e.Log.Error("sauvegarde", "Sauvegarde quotidienne impossible", "erreur", err)
		}
	}
	n := e.Backup.Prune(ctx, e.Int("backup.retention_days", 30))
	ret := e.Int("log.retention_days", 90)
	e.Store.Prune(ctx, ret)
	e.Log.Prune(ret)
	e.Log.Info("surveillance", "Maintenance quotidienne effectuée", "sauvegardes_supprimees", n)
}
