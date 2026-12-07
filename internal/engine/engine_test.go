package engine

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/helpmeniger/pos-wan/internal/diag"
	"github.com/helpmeniger/pos-wan/internal/dnsmgr"
	"github.com/helpmeniger/pos-wan/internal/logx"
	"github.com/helpmeniger/pos-wan/internal/paths"
	"github.com/helpmeniger/pos-wan/internal/store"
	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

func newEngine(t *testing.T) (*Engine, *sysexec.Fake) {
	t.Helper()
	l := paths.New(t.TempDir())
	lg, err := logx.New(l.Logs, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	fk := &sysexec.Fake{}
	e, err := New(Options{Layout: l, Runner: fk, Log: lg, ExePath: "C:\\MARWA\\marwa-server-manager.exe", NoListen: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.Close(); lg.Close() })
	return e, fk
}

func TestPublishApplicationRoutesThroughProxy(t *testing.T) {
	e, _ := newEngine(t)
	ctx := context.Background()
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "caisse "+r.URL.Path) }))
	defer up.Close()
	a := &store.Application{Name: "POS MARWA", LocalURL: up.URL + "/pos-marwa/public", PublicHost: "pos.example.com", HTTPS: true}
	if err := e.SaveApp(ctx, a, "test"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.BlockedPaths, "/.env") {
		t.Fatal("chemins sensibles non bloqués par défaut")
	}
	if code, _ := e.Proxy.LocalRequest("pos.example.com", "/"); code != 503 {
		t.Fatalf("application non publiée : attendu 503, obtenu %d", code)
	}
	if _, err := e.SetAppPublished(ctx, a.ID, true, "test"); err != nil {
		t.Fatal(err)
	}
	if code, _ := e.Proxy.LocalRequest("pos.example.com", "/"); code != 200 {
		t.Fatalf("application publiée : attendu 200, obtenu %d", code)
	}
	if code, _ := e.Proxy.LocalRequest("pos.example.com", "/.env"); code != 404 {
		t.Fatalf(".env doit être bloqué : %d", code)
	}
	// second independent sub-domain
	b := &store.Application{Name: "Stock", LocalURL: up.URL + "/stock", PublicHost: "stock.example.com", HTTPS: true, Enabled: true}
	if err := e.SaveApp(ctx, b, "test"); err != nil {
		t.Fatal(err)
	}
	if len(e.Proxy.Routes()) != 2 {
		t.Fatalf("routes : %d", len(e.Proxy.Routes()))
	}
	// kill switch
	if err := e.SetKillSwitch(ctx, true, "test"); err != nil {
		t.Fatal(err)
	}
	if code, _ := e.Proxy.LocalRequest("stock.example.com", "/"); code != 503 {
		t.Fatalf("arrêt d'urgence : %d", code)
	}
	e.SetKillSwitch(ctx, false, "test")
	// unpublish immediately
	e.SetAppPublished(ctx, a.ID, false, "test")
	if code, _ := e.Proxy.LocalRequest("pos.example.com", "/"); code != 503 {
		t.Fatalf("dépublication : %d", code)
	}
	ops, _ := e.Store.ListOperations(ctx, 50)
	if len(ops) < 5 {
		t.Fatalf("toutes les opérations doivent être journalisées : %d", len(ops))
	}
	// duplicate public host refused
	dup := &store.Application{Name: "Autre", LocalURL: up.URL, PublicHost: "stock.example.com", HTTPS: true}
	if err := e.SaveApp(ctx, dup, "test"); err == nil {
		t.Fatal("adresse publique en double acceptée")
	}
}

func TestDomainSecretIsEncrypted(t *testing.T) {
	e, _ := newEngine(t)
	ctx := context.Background()
	d, err := e.SaveDomain(ctx, &DomainInput{Name: "monpos.duckdns.org", DDNSProvider: "duckdns", DDNSEnabled: true, Secret: "jeton-tres-secret", DDNSConfig: dnsmgr.DDNSConfig{Domain: "monpos"}}, "test")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := e.Store.GetSecret(ctx, "ddns."+d.Name)
	if err != nil || len(raw) == 0 || bytes.Contains(raw, []byte("jeton-tres-secret")) {
		t.Fatalf("secret stocké en clair ou absent (%v)", err)
	}
	db, _ := os.ReadFile(e.L.DBPath())
	if bytes.Contains(db, []byte("jeton-tres-secret")) {
		t.Fatal("secret présent en clair dans la base")
	}
	plain, err := e.Vault.Get(ctx, "ddns."+d.Name)
	if err != nil || string(plain) != "jeton-tres-secret" {
		t.Fatalf("déchiffrement : %q %v", plain, err)
	}
}

func TestWindowsFixRefusedOffWindowsAndNotClaimed(t *testing.T) {
	if IsWindows() {
		t.Skip("comportement hors Windows")
	}
	e, fk := newEngine(t)
	ctx := context.Background()
	d := &store.Diagnostic{StartedAt: time.Now(), FinishedAt: time.Now(), Kind: "full", Overall: "error", Data: "{}",
		Findings: []*store.Finding{{Code: "FW_PROXY_BLOCKED", Title: "Pare-feu", Severity: "error", Component: "Pare-feu Windows", AutoFix: true, FixID: "firewall.allow_proxy"}}}
	if err := e.Store.SaveDiagnostic(ctx, d); err != nil {
		t.Fatal(err)
	}
	out, err := e.ApplyFix(ctx, d.Findings[0].ID, "test")
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != "failed" || out.Verified || out.Executed {
		t.Fatalf("une correction non exécutée ne doit jamais être annoncée réussie : %+v", out)
	}
	if len(fk.Calls) != 0 {
		t.Fatalf("aucune commande ne doit être lancée : %v", fk.Calls)
	}
	f, _ := e.Store.GetFinding(ctx, d.Findings[0].ID)
	if f.Status != "failed" {
		t.Fatalf("statut enregistré : %q", f.Status)
	}
	if _, err := e.AddRouterMapping(ctx, 3306, 3306, "test"); err == nil {
		t.Fatal("redirection vers MySQL acceptée")
	}
}

func TestRollbackRemovesOnlyOurRule(t *testing.T) {
	e, fk := newEngine(t)
	ctx := context.Background()
	fk.On("Remove-NetFirewallRule", "", nil)
	id := e.op(ctx, "test", "pare-feu", "Autorisation", "8880,8443", nil, "", Rollback{Type: "firewall.remove", Name: "MARWA-ALLOW-PROXY-8880-8443"})
	if err := e.RollbackOperation(ctx, id, "test"); err != nil {
		t.Fatal(err)
	}
	if !fk.Called("MARWA-ALLOW-PROXY-8880-8443") {
		t.Fatalf("règle non supprimée : %v", fk.Calls)
	}
	if err := e.RollbackOperation(ctx, id, "test"); err == nil {
		t.Fatal("double retour arrière accepté")
	}
	if err := e.FW.RemoveRule(ctx, "Core Networking - DNS"); err == nil {
		t.Fatal("suppression d'une règle Windows non créée par MARWA acceptée")
	}
}

func TestReportGeneration(t *testing.T) {
	e, _ := newEngine(t)
	ctx := context.Background()
	if _, err := e.GenerateReport(ctx, 0, "test"); err == nil {
		t.Fatal("rapport sans diagnostic accepté")
	}
	s := &diag.Snapshot{StartedAt: time.Now(), Kind: "full"}
	s.Trees = diag.BuildTrees(s)
	fs := diag.Analyze(s)
	d := &store.Diagnostic{StartedAt: time.Now(), FinishedAt: time.Now(), Kind: "full", Overall: diag.Overall(fs), Summary: diag.Summary(fs), Data: `{"kind":"full"}`, Findings: fs}
	if err := e.Store.SaveDiagnostic(ctx, d); err != nil {
		t.Fatal(err)
	}
	rec, err := e.GenerateReport(ctx, 0, "test")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(rec.Path)
	if err != nil || !bytes.HasPrefix(b, []byte("%PDF")) || rec.Size < 1000 {
		t.Fatalf("PDF invalide (%d octets, %v)", rec.Size, err)
	}
}

func TestSettingsValidation(t *testing.T) {
	e, _ := newEngine(t)
	ctx := context.Background()
	if err := e.SaveSettings(ctx, map[string]string{"monitor.interval": "abc"}, "test"); err == nil {
		t.Fatal("intervalle invalide accepté")
	}
	if err := e.SaveSettings(ctx, map[string]string{"inconnu": "1"}, "test"); err == nil {
		t.Fatal("paramètre inconnu accepté")
	}
	if err := e.SaveSettings(ctx, map[string]string{"monitor.interval": "120"}, "test"); err != nil {
		t.Fatal(err)
	}
	if e.Int("monitor.interval", 0) != 120 {
		t.Fatal("paramètre non enregistré")
	}
}

var _ = errors.New
