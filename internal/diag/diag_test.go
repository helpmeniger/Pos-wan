package diag

import (
	"strings"
	"testing"
	"time"

	"github.com/helpmeniger/pos-wan/internal/certs"
	"github.com/helpmeniger/pos-wan/internal/dbcheck"
	"github.com/helpmeniger/pos-wan/internal/dnsmgr"
	"github.com/helpmeniger/pos-wan/internal/external"
	"github.com/helpmeniger/pos-wan/internal/firewall"
	"github.com/helpmeniger/pos-wan/internal/ipx"
	"github.com/helpmeniger/pos-wan/internal/nat"
	"github.com/helpmeniger/pos-wan/internal/netinfo"
	"github.com/helpmeniger/pos-wan/internal/ports"
	"github.com/helpmeniger/pos-wan/internal/proxy"
	"github.com/helpmeniger/pos-wan/internal/publicip"
	"github.com/helpmeniger/pos-wan/internal/store"
	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

var _ = sysexec.Quote

// healthy returns a snapshot of a correctly configured server publishing POS MARWA.
func healthy() *Snapshot {
	ad := netinfo.Adapter{Index: 4, Name: "Ethernet", Status: "Up", IPv4: []string{"192.168.1.20"}, PrefixLen: 24, Gateway: "192.168.1.1", DNS: []string{"1.1.1.1"}}
	app := &store.Application{ID: 1, Name: "POS MARWA", LocalURL: "http://127.0.0.1/pos-marwa/public", LocalPort: 80, Enabled: true, PublicHost: "pos.example.com", HTTPS: true, Technology: "Laravel (PHP)"}
	return &Snapshot{
		StartedAt: time.Now(),
		Network:   &netinfo.Info{Adapters: []netinfo.Adapter{ad}, Primary: &ad},
		Conn:      &netinfo.Connectivity{Online: true, DNSWorks: true, HTTPWorks: true, GatewayReach: true},
		Public:    &publicip.Result{IPv4: "203.0.113.10", IPv4Class: ipx.ClassPublic, IPv4Agree: 3, IPv4Sources: 3},
		Router:    &nat.RouterInfo{Gateway: "192.168.1.1", WANIP: "203.0.113.10"},
		NAT:       nat.Classify("192.168.1.20", "203.0.113.10", "203.0.113.10", nil),
		Listeners: []ports.Listener{{Port: 8880, Address: "0.0.0.0", Process: "marwa-server-manager"}, {Port: 8443, Address: "0.0.0.0", Process: "marwa-server-manager"}},
		Proxy:     proxy.Status{Running: true, HTTPAddr: ":8880", HTTPSAddr: ":8443", Routes: 1},
		HTTPPort:  8880, HTTPSPort: 8443,
		Apps: []*AppFacts{{
			App: app, LocalTCP: true, Local: &ports.HTTPProbe{StatusCode: 200}, ViaProxy: 200,
			DB:       &dbcheck.Result{Kind: "mysql", Host: "127.0.0.1", Port: 3306, Reachable: true, Version: "8.0"},
			DNS:      &dnsmgr.Check{Host: "pos.example.com", ExpectedV4: "203.0.113.10", Status: "ok", Propagation: 100},
			Cert:     &certs.Info{Host: "pos.example.com", Present: true, Status: "valid", DaysLeft: 80, NameMatch: true, Trusted: true},
			External: &external.Result{Status: "reachable", TokenMatch: true, Detail: "Confirmé"},
		}},
		Mappings:    []MappingFacts{{External: 80, Internal: 8880, Verified: "yes"}, {External: 443, Internal: 8443, Verified: "yes"}},
		ExternalRan: true,
		Ext80:       &external.Result{Status: "reachable", TokenMatch: true, Target: external.Target{ExpectToken: "t"}},
		Ext443:      &external.Result{Status: "reachable", TokenMatch: true, Target: external.Target{ExpectToken: "t"}},
	}
}

func run(s *Snapshot) ([]*store.Finding, map[string][]TreeNode) {
	s.Trees = BuildTrees(s)
	return Analyze(s), s.Trees
}

func find(fs []*store.Finding, code string) *store.Finding {
	for _, f := range fs {
		if f.Code == code {
			return f
		}
	}
	return nil
}

func codes(fs []*store.Finding) string {
	var c []string
	for _, f := range fs {
		c = append(c, f.Code+"("+f.Severity+")")
	}
	return strings.Join(c, " ")
}

func mustHave(t *testing.T, fs []*store.Finding, code, sev string) *store.Finding {
	t.Helper()
	f := find(fs, code)
	if f == nil {
		t.Fatalf("finding %s absent ; présents : %s", code, codes(fs))
	}
	if sev != "" && f.Severity != sev {
		t.Fatalf("%s : gravité %s, attendu %s", code, f.Severity, sev)
	}
	if f.Title == "" || f.Component == "" {
		t.Fatalf("%s : titre/composant manquant", code)
	}
	return f
}

func TestHealthyServerHasNoBlocking(t *testing.T) {
	fs, trees := run(healthy())
	for _, f := range fs {
		if f.Severity == Critical || f.Severity == Error {
			if !strings.HasPrefix(f.Code, "SYS_") && !strings.HasPrefix(f.Code, "FW_") {
				t.Errorf("problème inattendu sur un serveur sain : %s %s — %s", f.Code, f.Severity, f.Result)
			}
		}
	}
	mustHave(t, fs, "EXT_443_OK", Info)
	mustHave(t, fs, "DNS_OK", Info)
	mustHave(t, fs, "TLS_OK", Info)
	if b := Blocking(trees["pos.example.com"]); b != nil {
		t.Fatalf("aucun blocage attendu, trouvé %q (%s)", b.Name, b.Detail)
	}
}

func TestCGNAT(t *testing.T) {
	s := healthy()
	s.Router.WANIP = "100.72.10.5"
	s.NAT = nat.Classify("192.168.1.20", "100.72.10.5", "203.0.113.10", nil)
	s.Ext443 = &external.Result{Status: "unreachable", Target: external.Target{ExpectToken: "t"}}
	s.Ext80 = &external.Result{Status: "unreachable", Target: external.Target{ExpectToken: "t"}}
	fs, trees := run(s)
	f := mustHave(t, fs, "NAT_CGNAT", Critical)
	if f.Solution == "" || !strings.Contains(f.Solution, "opérateur") {
		t.Fatalf("solution CGNAT absente : %q", f.Solution)
	}
	b := Blocking(trees[GlobalTree])
	if b == nil || !strings.Contains(b.Name, "NAT") {
		t.Fatalf("le blocage doit être localisé au NAT/CGNAT, obtenu %+v", b)
	}
}

func TestDoubleNAT(t *testing.T) {
	s := healthy()
	s.Router.WANIP = "192.168.0.10"
	s.NAT = nat.Classify("192.168.1.20", "192.168.0.10", "203.0.113.10", nil)
	fs, _ := run(s)
	mustHave(t, fs, "NAT_DOUBLE", Error)
}

func TestDatabaseStopped(t *testing.T) {
	s := healthy()
	a := s.Apps[0]
	a.DB = &dbcheck.Result{Kind: "mysql", Host: "127.0.0.1", Port: 3306, Reachable: false, Error: "connection refused"}
	a.DBService, a.DBServiceStat = "wampmysqld64", "Stopped"
	fs, trees := run(s)
	f := mustHave(t, fs, "APP_DB_DOWN", Critical)
	if !f.AutoFix || f.FixID != "service.start:wampmysqld64" {
		t.Fatalf("réparation attendue service.start:wampmysqld64, obtenu %v %q", f.AutoFix, f.FixID)
	}
	if b := Blocking(trees["pos.example.com"]); b == nil || !strings.Contains(b.Name, "Base") {
		t.Fatalf("blocage attendu sur la base de données, obtenu %+v", b)
	}
}

func TestWebServerStopped(t *testing.T) {
	s := healthy()
	a := s.Apps[0]
	a.LocalTCP, a.Local, a.LocalTCPError = false, nil, "connection refused"
	a.App.WindowsService, a.ServiceStatus = "wampapache64", "Stopped"
	fs, trees := run(s)
	f := mustHave(t, fs, "APP_DOWN", Critical)
	if f.Title != "Serveur web arrêté" || f.FixID != "service.start:wampapache64" {
		t.Fatalf("titre/réparation inattendus : %q %q", f.Title, f.FixID)
	}
	if b := Blocking(trees["pos.example.com"]); b == nil || b.Layer != 1 {
		t.Fatalf("le blocage doit être la couche 1 (application), obtenu %+v", b)
	}
}

func TestWrongDNS(t *testing.T) {
	s := healthy()
	s.Apps[0].DNS = &dnsmgr.Check{Host: "pos.example.com", ExpectedV4: "203.0.113.10", Status: "wrong_ip", Problems: []string{"pointe vers 198.51.100.7"}}
	fs, trees := run(s)
	mustHave(t, fs, "DNS_WRONG_IP", Error)
	if b := Blocking(trees["pos.example.com"]); b == nil || b.Name != "DNS" {
		t.Fatalf("blocage attendu sur le DNS, obtenu %+v", b)
	}
}

func TestDNSMissing(t *testing.T) {
	s := healthy()
	s.Apps[0].DNS = &dnsmgr.Check{Host: "pos.example.com", ExpectedV4: "203.0.113.10", Status: "nxdomain", Problems: []string{"n'existe pas"}}
	fs, _ := run(s)
	mustHave(t, fs, "DNS_NXDOMAIN", Error)
}

func TestInvalidCertificates(t *testing.T) {
	for status, code := range map[string]string{"expired": "TLS_EXPIRED", "mismatch": "TLS_MISMATCH", "untrusted": "TLS_UNTRUSTED", "missing": "TLS_MISSING", "expiring": "TLS_EXPIRING"} {
		s := healthy()
		s.Apps[0].Cert = &certs.Info{Host: "pos.example.com", Present: status != "missing", Status: status}
		fs, _ := run(s)
		mustHave(t, fs, code, "")
	}
}

func TestPortsBlockedByISP(t *testing.T) {
	s := healthy()
	s.Ext80 = &external.Result{Status: "unreachable", Target: external.Target{ExpectToken: "t"}}
	s.Ext443 = &external.Result{Status: "unreachable", Target: external.Target{ExpectToken: "t"}}
	s.ISP = &ISPTest{Done: true, AltPort: 41234, AltResult: "reachable", BlockedPort: []int{80, 443}, Detail: "port 41234 joignable, 80/443 non"}
	fs, _ := run(s)
	mustHave(t, fs, "EXT_ISP_BLOCK", Critical)
	mustHave(t, fs, "EXT_443_DOWN", Critical)
}

func TestExternalUnverifiedNeverClaimsReachable(t *testing.T) {
	s := healthy()
	s.Ext80 = &external.Result{Status: "unverified", Detail: "aucun point de contrôle"}
	s.Ext443 = &external.Result{Status: "unverified", Detail: "aucun point de contrôle"}
	s.Apps[0].External = &external.Result{Status: "unverified"}
	fs, _ := run(s)
	mustHave(t, fs, "EXT_443_UNVERIFIED", Warning)
	if find(fs, "EXT_443_OK") != nil || find(fs, "EXT_APP_OK") != nil {
		t.Fatal("ne doit jamais prétendre l'accessibilité sans confirmation extérieure")
	}
}

func TestAnotherDeviceAnswers(t *testing.T) {
	s := healthy()
	s.Ext80 = &external.Result{Status: "unreachable", TokenMatch: false, Target: external.Target{ExpectToken: "t"}, Nodes: []external.Node{{Node: "fr1", HTTPStatus: 401}}}
	fs, _ := run(s)
	mustHave(t, fs, "EXT_NOT_OURS", Error)
}

func TestOffline(t *testing.T) {
	s := healthy()
	s.Conn = &netinfo.Connectivity{Online: false, GatewayReach: false, Errors: []string{"passerelle injoignable"}}
	s.Public = &publicip.Result{}
	s.NAT = nat.Classify("192.168.1.20", "", "", nil)
	fs, trees := run(s)
	if Overall(fs) != Critical && Overall(fs) != Error {
		t.Fatalf("état global attendu critique/erreur, obtenu %s (%s)", Overall(fs), codes(fs))
	}
	if b := Blocking(trees[GlobalTree]); b == nil || b.Layer > 2 {
		t.Fatalf("blocage attendu sur la connexion Internet, obtenu %+v", b)
	}
}

func TestIPInstability(t *testing.T) {
	s := healthy()
	s.IPChanges30d, s.IPHistoryDays = 6, 30
	fs, _ := run(s)
	found := false
	for _, f := range fs {
		if strings.HasPrefix(f.Code, "INET_IP") && f.Severity != Info {
			found = true
		}
	}
	if !found {
		t.Fatalf("changements d'IP fréquents non signalés : %s", codes(fs))
	}
}

func TestProxyNotRunning(t *testing.T) {
	s := healthy()
	s.Proxy = proxy.Status{Running: false, HTTPSError: "bind: address already in use"}
	fs, _ := run(s)
	if Overall(fs) == "ok" {
		t.Fatal("un proxy arrêté doit être signalé")
	}
	found := false
	for _, f := range fs {
		if strings.HasPrefix(f.Code, "PROXY_") && Rank(f.Severity) >= Rank(Error) {
			found = true
		}
	}
	if !found {
		t.Fatalf("aucun constat PROXY_ : %s", codes(fs))
	}
}

func TestDatabasePortExposed(t *testing.T) {
	s := healthy()
	s.Listeners = append(s.Listeners, ports.Listener{Port: 3306, Address: "0.0.0.0", Process: "mysqld"})
	s.Firewall = &firewall.Status{Profiles: []firewall.Profile{{Name: "Public", Enabled: true}},
		Related: []firewall.Rule{{Name: "mysqld", Enabled: true, Action: "Allow", Direction: "Inbound", Ports: "Any", Remote: "Any"}}}
	fs, _ := run(s)
	f := find(fs, "PORT_DB_EXPOSED")
	if f == nil {
		t.Fatalf("exposition MySQL non signalée : %s", codes(fs))
	}
	if f.Severity != Critical || f.FixID != "firewall.block_db:3306" {
		t.Fatalf("attendu critique + firewall.block_db:3306, obtenu %s %q", f.Severity, f.FixID)
	}
	// once blocked by MARWA, the finding disappears
	s.Firewall.Ours = []firewall.Rule{{Name: "MARWA-BLOCK-DB-3306", Enabled: true, Action: "Block", Direction: "Inbound", Ports: "3306", Ours: true}}
	if fs, _ := run(s); find(fs, "PORT_DB_EXPOSED") != nil {
		t.Fatal("le constat doit disparaître après le blocage")
	}
}

func TestSummaryAndOverall(t *testing.T) {
	fs := []*store.Finding{{Severity: Info}, {Severity: Warning}, {Severity: Error}}
	if Overall(fs) != Error {
		t.Fatalf("Overall = %s", Overall(fs))
	}
	if !strings.Contains(Summary(fs), "1 erreur") {
		t.Fatalf("Summary = %s", Summary(fs))
	}
}

func TestRouterWithAndWithoutUPnP(t *testing.T) {
	// UPnP available, mapping missing: automatic repair proposed
	s := healthy()
	s.Router.AutoConfig, s.Router.UPnP.Available = true, true
	s.Mappings = []MappingFacts{{External: 443, Internal: 8443, Verified: "no"}}
	fs, _ := run(s)
	if f := mustHave(t, fs, "RT_MAPPING_MISSING", Error); f.FixID != "router.map" || !strings.Contains(f.Solution, "UPnP") {
		t.Fatalf("réparation UPnP attendue : %q %q", f.FixID, f.Solution)
	}
	// no UPnP/NAT-PMP/PCP: manual instructions, no automatic repair
	s = healthy()
	s.Router.AutoConfig = false
	s.Mappings = []MappingFacts{{External: 443, Internal: 8443, Verified: "no"}}
	fs, _ = run(s)
	mustHave(t, fs, "RT_NO_AUTOCONFIG", Warning)
	f := mustHave(t, fs, "RT_MAPPING_MISSING", Error)
	if f.AutoFix || !strings.Contains(f.Solution, "port externe 443") || !strings.Contains(f.Solution, "192.168.1.20") {
		t.Fatalf("instructions manuelles attendues : %v %q", f.AutoFix, f.Solution)
	}
}
