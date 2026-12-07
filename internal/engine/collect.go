package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/helpmeniger/pos-wan/internal/apps"
	"github.com/helpmeniger/pos-wan/internal/certs"
	"github.com/helpmeniger/pos-wan/internal/dbcheck"
	"github.com/helpmeniger/pos-wan/internal/diag"
	"github.com/helpmeniger/pos-wan/internal/external"
	"github.com/helpmeniger/pos-wan/internal/firewall"
	"github.com/helpmeniger/pos-wan/internal/nat"
	"github.com/helpmeniger/pos-wan/internal/ports"
	"github.com/helpmeniger/pos-wan/internal/store"
)

// CollectOptions select the checks of a diagnostic run.
type CollectOptions struct {
	Kind     string // full, quick, external, verify
	External bool   // run tests from the Internet
	Speed    bool   // measure download speed
	ISPTest  bool   // allow a temporary router port for the operator filtering test
	Router   bool   // router discovery (UPnP/NAT-PMP/PCP)
}

// Collect gathers every fact needed by the diagnostic engine.
func (e *Engine) Collect(ctx context.Context, o CollectOptions) *diag.Snapshot {
	start := time.Now()
	s := &diag.Snapshot{StartedAt: start, Kind: o.Kind, ExePath: e.ExePath, HTTPPort: e.HTTPPort, HTTPSPort: e.HTTPSPort,
		KillSwitch: e.Proxy.Suspended()}
	var wg sync.WaitGroup
	run := func(f func()) { wg.Add(1); go func() { defer wg.Done(); f() }() }
	run(func() {
		if i, err := e.Sys.Collect(ctx); err != nil {
			s.SystemErr = err.Error()
		} else {
			s.System = i
		}
	})
	run(func() {
		if n, err := e.Net.Collect(ctx); err != nil {
			s.NetworkErr = err.Error()
		} else {
			s.Network = n
		}
	})
	run(func() {
		if l, err := e.Ports.Listeners(ctx); err != nil {
			s.ListenersErr = err.Error()
		} else {
			s.Listeners = l
		}
	})
	run(func() { s.Public = e.PublicIP.Detect(ctx) })
	run(func() {
		watch := []int{e.HTTPPort, e.HTTPSPort, 80, 443}
		for p := range firewall.DatabasePorts {
			watch = append(watch, p)
		}
		for p := range firewall.SensitivePorts {
			watch = append(watch, p)
		}
		if st, err := e.FW.Status(ctx, watch); err != nil {
			s.FirewallErr = err.Error()
		} else {
			s.Firewall = st
		}
	})
	wg.Wait()

	gw, lip := "", s.LocalIP()
	if s.Network != nil && s.Network.Primary != nil {
		gw = s.Network.Primary.Gateway
	}
	var hops []string
	run(func() { s.Conn = e.Tester.Test(ctx, gw, o.Speed) })
	if o.Router {
		run(func() { s.Router = e.Router.DiscoverAll(ctx, gw, lip) })
	}
	wg.Wait()
	wan := ""
	if s.Router != nil {
		wan = s.Router.WANIP
	}
	if wan == "" && o.Router && s.PublicIPv4() != "" && lip != s.PublicIPv4() && e.TraceFn != nil {
		hops, _ = e.TraceFn(ctx)
	}
	s.NAT = nat.Classify(lip, wan, s.PublicIPv4(), hops)
	if s.NAT.Type == nat.TypeUnknown && s.Router == nil && e.Last() != nil && e.Last().NAT.Type != "" {
		s.NAT = e.Last().NAT // keep the last full classification for quick runs
	}
	s.Proxy = e.Proxy.Status()
	if e.noListen {
		s.Proxy.Running = true
	}
	e.collectIPHistory(ctx, s)
	e.collectApps(ctx, s)
	e.collectMappings(ctx, s)
	if o.External {
		e.collectExternal(ctx, s, o.ISPTest)
	} else if l := e.Last(); l != nil && l.ExternalRan && time.Since(l.StartedAt) < 24*time.Hour && o.Kind != "verify" {
		// Reuse the last external verdict (clearly dated) rather than pretending a new one.
		s.Ext80, s.Ext443, s.ISP = l.Ext80, l.Ext443, l.ISP
		for _, a := range s.Apps {
			for _, la := range l.Apps {
				if la.App != nil && a.App.ID == la.App.ID && la.External != nil {
					a.External = la.External
				}
			}
		}
	}
	s.Trees = diag.BuildTrees(s)
	s.Duration = time.Since(start)
	return s
}

func (e *Engine) collectIPHistory(ctx context.Context, s *diag.Snapshot) {
	if s.Public == nil || s.Public.IPv4 == "" {
		return
	}
	changed, prev, _ := e.Store.RecordIP(ctx, s.Public.IPv4, s.Public.IPv6)
	if changed {
		e.Log.Warn("réseau", "Changement d'adresse IP publique", "ancienne", prev.IPv4, "nouvelle", s.Public.IPv4)
	}
	hist, _ := e.Store.IPHistory(ctx, 500)
	if len(hist) == 0 {
		return
	}
	oldest := hist[len(hist)-1].TS
	s.IPHistoryDays = int(time.Since(oldest).Hours() / 24)
	limit := time.Now().AddDate(0, 0, -30)
	for i, h := range hist {
		if i < len(hist)-1 && h.TS.After(limit) {
			s.IPChanges30d++
		}
	}
}

func (e *Engine) collectApps(ctx context.Context, s *diag.Snapshot) {
	list, err := e.Store.ListApps(ctx)
	if err != nil {
		s.Errors = append(s.Errors, err.Error())
		return
	}
	domains, _ := e.Store.ListDomains(ctx)
	var wg sync.WaitGroup
	for _, a := range list {
		f := &diag.AppFacts{App: a}
		s.Apps = append(s.Apps, f)
		wg.Add(1)
		go func(f *diag.AppFacts) {
			defer wg.Done()
			e.collectApp(ctx, s, f, domains)
		}(f)
	}
	wg.Wait()
}

func (e *Engine) collectApp(ctx context.Context, s *diag.Snapshot, f *diag.AppFacts, domains []*store.Domain) {
	a := f.App
	host := hostOf(a.LocalURL)
	ok, _, err := ports.TCPOpen(ctx, host, a.LocalPort, 3*time.Second)
	f.LocalTCP = ok
	if err != nil {
		f.LocalTCPError = shortErr(err)
	}
	if ok {
		h := ""
		if a.PreserveHost && a.PublicHost != "" {
			h = a.PublicHost
		}
		f.Local = ports.ProbeHTTP(ctx, a.LocalURL, h, 10*time.Second)
		if h != "" && f.Local.Error == "" && f.Local.StatusCode == 404 {
			// The web server may not accept the public Host header: retry with the local one.
			if p2 := ports.ProbeHTTP(ctx, a.LocalURL, "", 10*time.Second); p2.OK() {
				f.Local = p2
				f.ViaProxyError = "le serveur web refuse l'en-tête Host public : désactivez « conserver l'en-tête Host »"
			}
		}
	}
	if a.WindowsService != "" {
		if s.System != nil && s.System.Service(a.WindowsService) != nil {
			f.ServiceStatus = s.System.Service(a.WindowsService).Status
		} else if st, err := e.Sys.ServiceStatus(ctx, a.WindowsService); err == nil {
			f.ServiceStatus = st
		}
	}
	if a.DatabaseKind != "" && a.DatabaseKind != "sqlite" {
		f.DB = dbcheck.Check(ctx, a.DatabaseKind, a.DatabaseHost, a.DatabasePort)
		if !f.DB.Reachable && s.System != nil {
			for _, sv := range s.System.Services {
				n := strings.ToLower(sv.Name)
				if strings.Contains(n, "mysql") || strings.Contains(n, "mariadb") {
					if !strings.EqualFold(sv.Status, "Running") {
						f.DBService, f.DBServiceStat = sv.Name, sv.Status
						break
					}
				}
			}
		}
	}
	if !a.Enabled || a.PublicHost == "" {
		return
	}
	if !s.KillSwitch && ok {
		f.ViaProxy, _ = e.Proxy.LocalRequest(a.PublicHost, "/")
	}
	for _, d := range domains {
		if d.Name == a.PublicHost || strings.HasSuffix(a.PublicHost, "."+d.Name) {
			if f.DomainID == 0 || d.Name == a.PublicHost {
				f.DomainID, f.DomainDDNS = d.ID, d.DDNSEnabled && d.DDNSProvider != ""
			}
		}
	}
	if pub := s.PublicIPv4(); pub != "" {
		v6 := ""
		if s.Public != nil {
			v6 = s.Public.IPv6
		}
		f.DNS = e.DNS.Verify(ctx, a.PublicHost, pub, v6)
	}
	f.Cert = e.inspectCert(ctx, a.PublicHost)
}

func (e *Engine) inspectCert(ctx context.Context, host string) *certs.Info {
	var in *certs.Info
	if !e.Proxy.HasCertificate(host) {
		in = &certs.Info{Host: host, Status: "missing", Error: "aucun certificat obtenu pour ce nom", CheckedAt: time.Now()}
	} else {
		in = certs.Inspect(ctx, fmt.Sprintf("127.0.0.1:%d", e.HTTPSPort), host, nil)
	}
	e.Store.SaveCert(ctx, &store.CertRecord{Domain: host, Issuer: in.Issuer, NotBefore: in.NotBefore, NotAfter: in.NotAfter,
		Source: "letsencrypt", Status: in.Status, Detail: certs.Describe(in)})
	return in
}

func (e *Engine) collectMappings(ctx context.Context, s *diag.Snapshot) {
	if len(s.Published()) == 0 || s.NAT.Type == nat.TypeDirect {
		return
	}
	upnp := s.Router != nil && s.Router.UPnP.Available
	stored, _ := e.Store.ListPorts(ctx)
	for _, m := range [][2]int{{80, e.HTTPPort}, {443, e.HTTPSPort}} {
		mf := diag.MappingFacts{External: m[0], Internal: m[1], Verified: "unknown"}
		if upnp {
			if okm, err := e.Router.HasMapping(ctx, m[0], m[1], s.LocalIP()); err == nil {
				mf.Verified, mf.Method = map[bool]string{true: "yes", false: "no"}[okm], "UPnP"
			}
		}
		for _, p := range stored {
			if p.ExternalPort == m[0] && p.RouterMethod != "" && mf.Method == "" {
				mf.Method = p.RouterMethod
			}
		}
		s.Mappings = append(s.Mappings, mf)
	}
}

func (e *Engine) collectExternal(ctx context.Context, s *diag.Snapshot, ispTest bool) {
	pub := s.PublicIPv4()
	s.ExternalRan = true
	checkers := e.Checkers(ctx)
	token := e.Setting("probe.token")
	if pub == "" {
		r := &external.Result{Status: "unverified", Detail: "IP publique inconnue", CheckedAt: time.Now()}
		s.Ext80, s.Ext443 = r, r
		return
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		s.Ext80 = external.Combine(ctx, checkers, external.Target{Kind: "http", Host: pub, Port: 80, Path: e.ProbePath(), ExpectToken: token})
	}()
	go func() {
		defer wg.Done()
		s.Ext443 = external.Combine(ctx, checkers, external.Target{Kind: "tcp", Host: pub, Port: 443})
	}()
	for _, a := range s.Published() {
		if a.DNS == nil || (a.DNS.Status != "ok" && a.DNS.Status != "partial" && a.DNS.Status != "aaaa_mismatch") {
			continue
		}
		wg.Add(1)
		go func(a *diag.AppFacts) {
			defer wg.Done()
			t := external.Target{Kind: "https", Host: a.App.PublicHost, Port: 443, Path: e.ProbePath(), ExpectToken: token}
			if a.Cert == nil || a.Cert.Status != "valid" && a.Cert.Status != "expiring" {
				t = external.Target{Kind: "http", Host: a.App.PublicHost, Port: 80, Path: e.ProbePath(), ExpectToken: token}
			}
			a.External = external.Combine(ctx, checkers, t)
		}(a)
	}
	wg.Wait()
	e.Log.Info("externe", "Test d'accès depuis Internet", "port80", s.Ext80.Status, "port443", s.Ext443.Status)
	if ispTest && s.Ext80.Status == "unreachable" && s.Ext443.Status == "unreachable" {
		s.ISP = e.ispTest(ctx, s, checkers, token)
	}
}

// ispTest maps a random high port temporarily to detect operator filtering of 80/443.
func (e *Engine) ispTest(ctx context.Context, s *diag.Snapshot, checkers []external.Checker, token string) *diag.ISPTest {
	t := &diag.ISPTest{}
	if s.Router == nil || !s.Router.AutoConfig {
		t.Detail = "test impossible : le routeur ne permet pas la création automatique d'une redirection temporaire"
		return t
	}
	if s.NAT.Type == nat.TypeCGNAT || s.NAT.Type == nat.TypeDoubleNAT {
		t.Detail = "test non pertinent : " + string(s.NAT.Type)
		return t
	}
	alt := 20000 + rand.Intn(30000)
	method, ext, err := e.Router.AddMapping(ctx, alt, e.HTTPPort, s.LocalIP(), "MARWA test temporaire", 600)
	e.op(ctx, "système", "routeur", "Redirection temporaire de test", fmt.Sprintf("%d→%d", alt, e.HTTPPort), err, "test de filtrage opérateur (supprimée après le test)", nil)
	if err != nil {
		t.Detail = "redirection temporaire impossible : " + err.Error()
		return t
	}
	defer func() {
		derr := e.Router.DeleteMapping(context.Background(), method, ext, e.HTTPPort)
		e.op(context.Background(), "système", "routeur", "Suppression de la redirection de test", fmt.Sprint(ext), derr, "", nil)
	}()
	r := external.Combine(ctx, checkers, external.Target{Kind: "http", Host: s.PublicIPv4(), Port: ext, Path: e.ProbePath(), ExpectToken: token})
	t.Done, t.AltPort, t.AltResult = true, ext, r.Status
	switch r.Status {
	case "reachable":
		t.BlockedPort = []int{80, 443}
		t.Detail = fmt.Sprintf("Le port de test %d est joignable alors que 80 et 443 ne le sont pas : l'opérateur filtre les ports 80/443 entrants.", ext)
	case "unreachable":
		t.Detail = fmt.Sprintf("Le port de test %d est également injoignable : le blocage n'est pas un filtrage des ports standard (vérifiez un équipement NAT amont ou le pare-feu du routeur).", ext)
	default:
		t.Detail = "Résultat du port de test non vérifiable."
	}
	return t
}

func hostOf(u string) string {
	s := strings.TrimPrefix(strings.TrimPrefix(u, "http://"), "https://")
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if strings.HasPrefix(s, "[") {
		if i := strings.Index(s, "]"); i > 0 {
			return s[1:i]
		}
	}
	if i := strings.LastIndex(s, ":"); i >= 0 {
		s = s[:i]
	}
	if s == "localhost" {
		return "127.0.0.1"
	}
	return s
}

func shortErr(err error) string {
	m := err.Error()
	if i := strings.LastIndex(m, ": "); i >= 0 {
		m = m[i+2:]
	}
	return m
}

// RunDiagnostic runs a diagnostic, stores it with its findings and returns it.
func (e *Engine) RunDiagnostic(ctx context.Context, o CollectOptions, actor string) (*store.Diagnostic, *diag.Snapshot, error) {
	if o.Kind == "" {
		o.Kind = "full"
	}
	e.Log.Info("diagnostic", "Diagnostic démarré", "type", o.Kind, "par", actor)
	s := e.Collect(ctx, o)
	fs := diag.Analyze(s)
	data, _ := json.Marshal(s)
	d := &store.Diagnostic{StartedAt: s.StartedAt, FinishedAt: time.Now(), Kind: o.Kind, Overall: diag.Overall(fs), Summary: diag.Summary(fs), Data: string(data), Findings: fs}
	if err := e.Store.SaveDiagnostic(ctx, d); err != nil {
		return nil, s, err
	}
	e.setLast(s)
	e.Log.Info("diagnostic", "Diagnostic terminé : "+d.Summary, "id", d.ID, "etat", d.Overall, "duree", s.Duration.String())
	return d, s, nil
}

// DetectApps scans for installed stacks and applications.
func (e *Engine) DetectApps(ctx context.Context) (*apps.Detection, error) {
	ls, err := e.Ports.Listeners(ctx)
	if err != nil && IsWindows() {
		return nil, err
	}
	d := e.Apps.Detect(ls)
	e.Log.Info("applications", "Détection des applications", "piles", len(d.Stacks), "applications", len(d.Candidates), "bases", len(d.Databases))
	return d, nil
}

// InspectCertificate checks the certificate of a host and stores the result.
func (e *Engine) InspectCertificate(ctx context.Context, host string) *certs.Info {
	return e.inspectCert(ctx, host)
}
