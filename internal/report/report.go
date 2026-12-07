// Package report generates the technical PDF report of a diagnostic and exports logs.
package report

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/helpmeniger/pos-wan/internal/diag"
	"github.com/helpmeniger/pos-wan/internal/store"
)

// Input gathers what the report needs.
type Input struct {
	Diagnostic *store.Diagnostic
	Snapshot   *diag.Snapshot
	Operations []*store.Operation
	Domains    []*store.Domain
	Certs      []*store.CertRecord
	Version    string
}

type doc struct {
	p  *fpdf.Fpdf
	tr func(string) string
}

var replacer = strings.NewReplacer("→", "->", "←", "<-", "≥", ">=", "≤", "<=", "✓", "OK", "✗", "X", " ", " ", " ", " ", "’", "'", "œ", "oe")

func (d *doc) t(s string) string { return d.tr(replacer.Replace(s)) }

func (d *doc) h1(s string) {
	d.p.Ln(3)
	d.p.SetFont("Helvetica", "B", 13)
	d.p.SetTextColor(16, 61, 120)
	d.p.CellFormat(0, 8, d.t(s), "B", 1, "L", false, 0, "")
	d.p.SetTextColor(30, 30, 30)
	d.p.Ln(1)
}

func (d *doc) kv(k, v string) {
	d.p.SetFont("Helvetica", "B", 9)
	d.p.CellFormat(55, 5, d.t(k), "", 0, "L", false, 0, "")
	d.p.SetFont("Helvetica", "", 9)
	d.p.MultiCell(0, 5, d.t(v), "", "L", false)
}

func (d *doc) para(s string) {
	d.p.SetFont("Helvetica", "", 9)
	d.p.MultiCell(0, 4.6, d.t(s), "", "L", false)
}

var sevLabel = map[string]string{"critical": "CRITIQUE", "error": "ERREUR", "warning": "AVERTISSEMENT", "info": "INFORMATION"}
var sevColor = map[string][3]int{"critical": {180, 20, 20}, "error": {220, 60, 40}, "warning": {230, 140, 0}, "info": {60, 110, 170}}

func (d *doc) finding(f *store.Finding) {
	c := sevColor[f.Severity]
	d.p.SetFillColor(c[0], c[1], c[2])
	d.p.SetTextColor(255, 255, 255)
	d.p.SetFont("Helvetica", "B", 8)
	d.p.CellFormat(30, 5, d.t(sevLabel[f.Severity]), "", 0, "C", true, 0, "")
	d.p.SetTextColor(30, 30, 30)
	d.p.SetFont("Helvetica", "B", 9.5)
	d.p.CellFormat(0, 5, d.t(" "+f.Title), "", 1, "L", false, 0, "")
	d.kv("Composant", f.Component)
	if f.Cause != "" {
		d.kv("Cause probable", f.Cause)
	}
	if f.Result != "" {
		d.kv("Résultat du diagnostic", f.Result)
	}
	if f.Solution != "" {
		d.kv("Solution recommandée", f.Solution)
	}
	auto := "Non (intervention manuelle)"
	if f.AutoFix {
		auto = "Oui, après autorisation de l'administrateur"
	}
	d.kv("Réparation automatique", auto)
	if f.FixResult != "" {
		d.kv("Résultat après réparation", f.FixResult)
	}
	d.p.Ln(2)
}

// Generate writes the PDF to path.
func Generate(path string, in *Input) error {
	p := fpdf.New("P", "mm", "A4", "")
	d := &doc{p: p, tr: p.UnicodeTranslatorFromDescriptor("")}
	p.SetMargins(15, 15, 15)
	p.SetAutoPageBreak(true, 18)
	p.AliasNbPages("{nb}")
	p.SetTitle("Rapport MARWA SERVER MANAGER", true)
	p.SetAuthor("MARWA SERVER MANAGER", true)
	p.SetFooterFunc(func() {
		p.SetY(-12)
		p.SetFont("Helvetica", "I", 8)
		p.SetTextColor(120, 120, 120)
		p.CellFormat(0, 6, d.t(fmt.Sprintf("MARWA SERVER MANAGER %s — rapport du %s — page %d/{nb}", in.Version, time.Now().Format("02/01/2006 15:04"), p.PageNo())), "", 0, "C", false, 0, "")
	})
	p.AddPage()
	p.SetFillColor(16, 61, 120)
	p.Rect(0, 0, 210, 32, "F")
	p.SetTextColor(255, 255, 255)
	p.SetFont("Helvetica", "B", 18)
	p.SetXY(15, 9)
	p.CellFormat(0, 8, d.t("MARWA SERVER MANAGER"), "", 1, "L", false, 0, "")
	p.SetFont("Helvetica", "", 11)
	p.SetX(15)
	p.CellFormat(0, 7, d.t("Rapport technique de diagnostic et de publication"), "", 1, "L", false, 0, "")
	p.SetTextColor(30, 30, 30)
	p.SetY(38)
	dg, s := in.Diagnostic, in.Snapshot
	if s == nil {
		s = &diag.Snapshot{}
	}
	d.kv("Diagnostic n°", fmt.Sprintf("%d (%s)", dg.ID, dg.Kind))
	d.kv("Date", dg.StartedAt.Local().Format("02/01/2006 15:04:05")+" (durée "+s.Duration.Round(time.Second).String()+")")
	d.kv("État général", map[string]string{"ok": "Opérationnel", "warning": "Avertissements", "error": "Problèmes détectés", "critical": "Problèmes critiques"}[dg.Overall])
	d.kv("Synthèse", dg.Summary)

	d.h1("1. Informations sur l'ordinateur")
	if i := s.System; i != nil {
		d.kv("Nom", i.Hostname)
		d.kv("Système", fmt.Sprintf("%s — %s (build %d, %s)", i.Edition, i.OSCaption, i.Build, i.Arch))
		d.kv("Processeur", fmt.Sprintf("%s — %d cœurs / %d threads, charge %.0f %%", i.CPUName, i.Cores, i.LogicalCPUs, i.CPULoad))
		d.kv("Mémoire", fmt.Sprintf("%d Mo, %d Mo libres", i.RAMTotalMB, i.RAMFreeMB))
		for _, dk := range i.Disks {
			d.kv("Disque "+dk.Drive, fmt.Sprintf("%.1f Go, %.1f Go libres (%.0f %%)", dk.SizeGB, dk.FreeGB, dk.FreePct))
		}
		d.kv("Droits administrateur", yesno(i.IsAdmin))
		d.kv("Redémarrage en attente", yesno(i.RebootPending))
	} else {
		d.para("Informations système indisponibles : " + s.SystemErr)
	}

	d.h1("2. Configuration réseau")
	if s.Network != nil && s.Network.Primary != nil {
		pr := s.Network.Primary
		d.kv("Carte réseau", pr.Name+" — "+pr.Description)
		d.kv("Adresse IP locale", fmt.Sprintf("%s / %s (%s)", s.LocalIP(), pr.Mask, map[bool]string{true: "DHCP", false: "statique"}[pr.DHCP]))
		d.kv("Passerelle", pr.Gateway)
		d.kv("Serveurs DNS", strings.Join(pr.DNS, ", "))
		d.kv("Débit du lien", pr.LinkSpeed)
	}
	if c := s.Conn; c != nil {
		d.kv("Connexion Internet", fmt.Sprintf("%s — latence %.0f ms, gigue %.0f ms, pertes %.0f %%", map[bool]string{true: "active", false: "absente"}[c.Online], c.LatencyMs, c.JitterMs, c.LossPct))
		if c.DownloadMbps > 0 {
			d.kv("Débit descendant mesuré", fmt.Sprintf("%.1f Mbit/s", c.DownloadMbps))
		}
	}

	d.h1("3. Adresse IP publique et NAT")
	if s.Public != nil {
		d.kv("IPv4 publique", fmt.Sprintf("%s (%d/%d services concordants)", s.Public.IPv4, s.Public.IPv4Agree, s.Public.IPv4Sources))
		d.kv("IPv6 publique", orDash(s.Public.IPv6))
	}
	d.kv("Situation NAT", fmt.Sprintf("%s (confiance %s)", s.NAT.Type, s.NAT.Confidence))
	d.para(s.NAT.Explanation)
	if r := s.Router; r != nil {
		d.kv("Routeur", fmt.Sprintf("%s %s — UPnP %s, NAT-PMP %s, PCP %s", r.UPnP.Manufacturer, r.UPnP.Model, yesno(r.UPnP.Available), yesno(r.NATPMP.Available), yesno(r.PCP.Available)))
		d.kv("IP WAN du routeur", orDash(r.WANIP))
	}

	d.h1("4. Résultats des tests et ports")
	d.kv("Reverse proxy", fmt.Sprintf("HTTP %d / HTTPS %d — %s", s.HTTPPort, s.HTTPSPort, map[bool]string{true: "en fonctionnement", false: "arrêté"}[s.Proxy.Running]))
	for _, m := range s.Mappings {
		d.kv(fmt.Sprintf("Redirection %d -> %d", m.External, m.Internal), map[string]string{"yes": "présente", "no": "absente", "unknown": "non vérifiable"}[m.Verified]+" "+m.Method)
	}
	if s.Ext80 != nil {
		d.kv("Port 80 depuis Internet", extTxt(s.Ext80.Status)+" — "+s.Ext80.Detail)
	}
	if s.Ext443 != nil {
		d.kv("Port 443 depuis Internet", extTxt(s.Ext443.Status)+" — "+s.Ext443.Detail)
	}
	if !s.ExternalRan && s.Ext80 == nil {
		d.para("Le test d'accès depuis Internet n'a pas été exécuté lors de ce diagnostic : l'accessibilité publique n'est pas confirmée.")
	}
	if s.ISP != nil && s.ISP.Detail != "" {
		d.kv("Filtrage opérateur", s.ISP.Detail)
	}

	d.h1("5. Applications détectées et publiées")
	if len(s.Apps) == 0 {
		d.para("Aucune application enregistrée.")
	}
	for _, a := range s.Apps {
		st := "non publiée"
		if a.App.Enabled {
			st = "publiée sur https://" + a.App.PublicHost
		}
		d.kv(a.App.Name, fmt.Sprintf("%s (%s) — %s — local : %s", a.App.LocalURL, a.App.Technology, st, map[bool]string{true: "en ligne", false: "hors ligne"}[a.LocalTCP]))
		if a.DB != nil {
			d.kv("   Base de données", fmt.Sprintf("%s %s:%d %s %s", a.DB.Kind, a.DB.Host, a.DB.Port, a.DB.Version, a.DB.Error))
		}
		if a.External != nil {
			d.kv("   Accès Internet", extTxt(a.External.Status)+" — "+a.External.Detail)
		}
		if tree, ok := s.Trees[a.App.PublicHost]; ok {
			if b := diag.Blocking(tree); b != nil {
				d.kv("   Point de blocage", b.Name+" : "+b.Detail)
			}
		}
	}

	d.h1("6. Domaines et certificats")
	if len(in.Domains) == 0 {
		d.para("Aucun domaine configuré.")
	}
	for _, dm := range in.Domains {
		d.kv(dm.Name, fmt.Sprintf("statut DNS %s, DNS dynamique %s %s", dm.Status, orDash(dm.DDNSProvider), dm.StatusDetail))
	}
	for _, c := range in.Certs {
		v := c.Status
		if !c.NotAfter.IsZero() {
			v += ", expire le " + c.NotAfter.Format("02/01/2006")
		}
		d.kv("Certificat "+c.Domain, v+" — "+c.Detail)
	}

	var problems, fixed []*store.Finding
	for _, f := range dg.Findings {
		if f.Status == "fixed" {
			fixed = append(fixed, f)
		} else if f.Severity != diag.Info {
			problems = append(problems, f)
		}
	}
	sort.SliceStable(problems, func(i, j int) bool { return diag.Rank(problems[i].Severity) > diag.Rank(problems[j].Severity) })
	d.h1("7. Problèmes rencontrés")
	if len(problems) == 0 && len(fixed) == 0 {
		d.para("Aucun problème détecté.")
	}
	for _, f := range append(append([]*store.Finding{}, fixed...), problems...) {
		d.finding(f)
	}

	d.h1("8. Corrections réalisées")
	n := 0
	for _, o := range in.Operations {
		if o.TS.Before(dg.StartedAt.Add(-time.Minute)) {
			continue
		}
		n++
		d.kv(o.TS.Local().Format("02/01 15:04"), fmt.Sprintf("[%s] %s %s — %s %s", o.Category, o.Action, o.Target, o.Status, o.Details))
	}
	if n == 0 {
		d.para("Aucune modification n'a été effectuée depuis ce diagnostic.")
	}

	d.h1("9. Problèmes non résolus et recommandations")
	if len(problems) == 0 {
		d.para("Aucun problème non résolu.")
	}
	for _, f := range problems {
		d.para(fmt.Sprintf("- [%s] %s : %s", sevLabel[f.Severity], f.Title, f.Solution))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return p.OutputFileAndClose(path)
}

func yesno(b bool) string {
	if b {
		return "oui"
	}
	return "non"
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func extTxt(s string) string {
	switch s {
	case "reachable":
		return "ACCESSIBLE (confirmé depuis Internet)"
	case "unreachable":
		return "INACCESSIBLE"
	}
	return "NON VÉRIFIÉ"
}

// ExportLogs writes a ZIP with log files, recent events and operations.
func ExportLogs(w io.Writer, logFiles []string, events []*store.Event, ops []*store.Operation) error {
	z := zip.NewWriter(w)
	for _, f := range logFiles {
		src, err := os.Open(f)
		if err != nil {
			continue
		}
		dst, err := z.Create("logs/" + filepath.Base(f))
		if err == nil {
			io.Copy(dst, src)
		}
		src.Close()
	}
	if dst, err := z.Create("events.json"); err == nil {
		json.NewEncoder(dst).Encode(events)
	}
	if dst, err := z.Create("operations.json"); err == nil {
		json.NewEncoder(dst).Encode(ops)
	}
	return z.Close()
}
