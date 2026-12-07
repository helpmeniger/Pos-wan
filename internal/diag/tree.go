package diag

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/helpmeniger/pos-wan/internal/nat"
)

// GlobalTree is the key of the server-level tree (independent of applications).
const GlobalTree = "_global"

// TreeNode is one layer of the access chain, from the application to the Internet.
type TreeNode struct {
	Layer  int    `json:"layer"`
	Name   string `json:"name"`
	Status string `json:"status"` // ok, warn, fail, unknown, skip
	Detail string `json:"detail"`
	Advice string `json:"advice,omitempty"`
}

// Blocking returns the first failing node (the precise blocking point), or nil.
func Blocking(nodes []TreeNode) *TreeNode {
	for i := range nodes {
		if nodes[i].Status == "fail" {
			return &nodes[i]
		}
	}
	return nil
}

func sameSubnet(ip, gw string, prefix int) bool {
	a, err1 := netip.ParseAddr(ip)
	b, err2 := netip.ParseAddr(gw)
	if err1 != nil || err2 != nil || prefix <= 0 {
		return true
	}
	p, err := a.Prefix(prefix)
	return err == nil && p.Contains(b)
}

type tb struct{ nodes []TreeNode }

func (t *tb) add(name, status, detail, advice string) {
	t.nodes = append(t.nodes, TreeNode{Layer: len(t.nodes) + 1, Name: name, Status: status, Detail: detail, Advice: advice})
}

// BuildTrees computes the diagnostic trees (one global, one per published application).
func BuildTrees(s *Snapshot) map[string][]TreeNode {
	out := map[string][]TreeNode{GlobalTree: globalTree(s)}
	for _, a := range s.Published() {
		out[a.App.PublicHost] = appTree(s, a)
	}
	return out
}

func connNode(s *Snapshot, t *tb) {
	switch {
	case s.Conn == nil:
		t.add("Connexion Internet", "unknown", "non testée", "")
	case s.Conn.Online:
		t.add("Connexion Internet", "ok", fmt.Sprintf("latence %.0f ms", s.Conn.LatencyMs), "")
	default:
		t.add("Connexion Internet", "fail", strings.Join(s.Conn.Errors, " ; "), "Rétablissez la connexion Internet du serveur.")
	}
}

func proxyNode(s *Snapshot, t *tb, via int, viaErr string) {
	px := s.Proxy
	switch {
	case !px.Running:
		t.add("Reverse proxy", "fail", "arrêté "+px.HTTPError+" "+px.HTTPSError, "Démarrez le reverse proxy (Configuration automatique).")
	case px.HTTPError != "" || px.HTTPSError != "":
		t.add("Reverse proxy", "fail", strings.TrimSpace(px.HTTPError+" "+px.HTTPSError), "Libérez le port ou choisissez un autre port interne.")
	case via == 0 && viaErr == "":
		t.add("Reverse proxy", "ok", fmt.Sprintf("écoute sur %d/%d", s.HTTPPort, s.HTTPSPort), "")
	case via > 0 && (via < 400 || via == 401):
		t.add("Reverse proxy", "ok", fmt.Sprintf("routage vérifié (statut %d)", via), "")
	default:
		t.add("Reverse proxy", "fail", fmt.Sprintf("routage en erreur (statut %d) %s", via, viaErr), "Vérifiez l'adresse locale de l'application.")
	}
}

func firewallNode(s *Snapshot, t *tb) {
	switch {
	case s.Firewall == nil:
		t.add("Pare-feu Windows", "unknown", "état non lu "+s.FirewallErr, "")
	default:
		var missing []string
		for _, p := range []int{s.HTTPPort, s.HTTPSPort} {
			if !s.Firewall.AllowsInbound(p, s.ExePath) || len(s.Firewall.BlockingRules(p)) > 0 {
				missing = append(missing, fmt.Sprint(p))
			}
		}
		if len(missing) > 0 {
			t.add("Pare-feu Windows", "fail", "ports bloqués : "+strings.Join(missing, ", "), "Autorisez les ports du reverse proxy (correction automatique disponible).")
		} else {
			t.add("Pare-feu Windows", "ok", "ports du reverse proxy autorisés", "")
		}
	}
}

func routerNode(s *Snapshot, t *tb) {
	if s.NAT.Type == nat.TypeDirect {
		t.add("Routeur (redirection de ports)", "skip", "non nécessaire : IP publique directe", "")
		return
	}
	status, var_ := "ok", []string{}
	unknown := false
	for _, m := range s.Mappings {
		switch m.Verified {
		case "no":
			status = "fail"
			var_ = append(var_, fmt.Sprintf("%d→%d absent", m.External, m.Internal))
		case "unknown":
			unknown = true
			var_ = append(var_, fmt.Sprintf("%d→%d non vérifiable", m.External, m.Internal))
		default:
			var_ = append(var_, fmt.Sprintf("%d→%d présent (%s)", m.External, m.Internal, m.Method))
		}
	}
	if len(s.Mappings) == 0 {
		t.add("Routeur (redirection de ports)", "unknown", "aucune application publiée", "")
		return
	}
	if status == "ok" && unknown {
		status = "unknown"
	}
	adv := ""
	if status == "fail" {
		adv = "Créez la redirection (automatique si UPnP/NAT-PMP/PCP, sinon manuelle dans l'interface du routeur)."
	}
	t.add("Routeur (redirection de ports)", status, strings.Join(var_, ", "), adv)
}

func natNode(s *Snapshot, t *tb) {
	switch s.NAT.Type {
	case nat.TypeCGNAT:
		t.add("NAT / CGNAT", "fail", "CGNAT : adresse publique partagée par l'opérateur", "Demandez une IP publique à l'opérateur ou utilisez un tunnel/VPS relais.")
	case nat.TypeDoubleNAT:
		t.add("NAT / CGNAT", "fail", "double NAT", "Box en mode bridge/DMZ ou redirection sur les deux équipements.")
	case nat.TypeNAT, nat.TypeDirect:
		t.add("NAT / CGNAT", "ok", string(s.NAT.Type)+" — "+s.NAT.Confidence, "")
	default:
		t.add("NAT / CGNAT", "unknown", "situation indéterminée", "")
	}
}

func ispNode(s *Snapshot, t *tb, reachable bool) {
	switch {
	case s.ISP != nil && s.ISP.Done && len(s.ISP.BlockedPort) > 0:
		t.add("Opérateur (filtrage des ports)", "fail", s.ISP.Detail, "Demandez la levée du filtrage ou utilisez un relais.")
	case reachable:
		t.add("Opérateur (filtrage des ports)", "ok", "aucun filtrage constaté", "")
	case s.ISP != nil && s.ISP.Done:
		t.add("Opérateur (filtrage des ports)", "unknown", s.ISP.Detail, "")
	default:
		t.add("Opérateur (filtrage des ports)", "unknown", "non testé", "")
	}
}

func globalTree(s *Snapshot) []TreeNode {
	t := &tb{}
	connNode(s, t)
	if s.PublicIPv4() != "" {
		t.add("Adresse IP publique", "ok", s.PublicIPv4(), "")
	} else {
		t.add("Adresse IP publique", "fail", "non détectée", "Vérifiez la connexion Internet.")
	}
	proxyNode(s, t, 0, "")
	firewallNode(s, t)
	routerNode(s, t)
	natNode(s, t)
	reach := (s.Ext80 != nil && s.Ext80.Status == "reachable") || (s.Ext443 != nil && s.Ext443.Status == "reachable")
	ispNode(s, t, reach)
	extNode(t, "Accès Internet port 80", s.Ext80 != nil, statusOf(s.Ext80 != nil, func() string { return s.Ext80.Status }), detailOf(s.Ext80 != nil, func() string { return s.Ext80.Detail }), s)
	extNode(t, "Accès Internet port 443", s.Ext443 != nil, statusOf(s.Ext443 != nil, func() string { return s.Ext443.Status }), detailOf(s.Ext443 != nil, func() string { return s.Ext443.Detail }), s)
	return t.nodes
}

func statusOf(ok bool, f func() string) string {
	if !ok {
		return ""
	}
	return f()
}

func detailOf(ok bool, f func() string) string {
	if !ok {
		return ""
	}
	return f()
}

func extNode(t *tb, name string, ran bool, status, detail string, s *Snapshot) {
	switch {
	case !ran:
		t.add(name, "unknown", "test extérieur non exécuté", "Lancez « TESTER L'ACCÈS DEPUIS INTERNET ».")
	case status == "reachable":
		t.add(name, "ok", detail, "")
	case status == "unreachable":
		var unk []string
		for _, n := range t.nodes {
			if n.Status == "unknown" {
				unk = append(unk, n.Name)
			}
		}
		adv := "Le blocage se situe entre Internet et le serveur."
		if len(unk) > 0 {
			adv += " Points non vérifiables à contrôler en priorité : " + strings.Join(unk, ", ") + "."
		}
		t.add(name, "fail", detail, adv)
	default:
		t.add(name, "unknown", detail, "Configurez un point de contrôle extérieur.")
	}
}

func appTree(s *Snapshot, a *AppFacts) []TreeNode {
	t := &tb{}
	switch {
	case !a.LocalTCP:
		t.add("Application / serveur web", "fail", "port local "+fmt.Sprint(a.App.LocalPort)+" fermé "+a.LocalTCPError, "Démarrez l'application ou son service Windows.")
	case a.Local != nil && !a.Local.OK():
		d := a.Local.Error
		if d == "" {
			d = fmt.Sprintf("statut HTTP %d", a.Local.StatusCode)
		}
		t.add("Application / serveur web", "fail", d, "Corrigez l'erreur de l'application (voir les problèmes détectés).")
	default:
		t.add("Application / serveur web", "ok", a.App.LocalURL, "")
	}
	if a.DB != nil {
		if a.DB.Reachable && a.DB.Error == "" {
			t.add("Base de données", "ok", a.DB.Flavor+" "+a.DB.Version, "")
		} else {
			t.add("Base de données", "fail", a.DB.Error, "Démarrez le serveur de base de données.")
		}
	}
	proxyNode(s, t, a.ViaProxy, a.ViaProxyError)
	firewallNode(s, t)
	routerNode(s, t)
	natNode(s, t)
	ispNode(s, t, a.External != nil && a.External.Status == "reachable")
	switch {
	case a.DNS == nil:
		t.add("DNS", "unknown", "non vérifié", "")
	case a.DNS.Status == "ok":
		t.add("DNS", "ok", a.App.PublicHost+" → "+a.DNS.ExpectedV4, "")
	case a.DNS.Status == "partial":
		t.add("DNS", "warn", strings.Join(a.DNS.Problems, " "), "")
	default:
		t.add("DNS", "fail", strings.Join(a.DNS.Problems, " "), "Corrigez l'enregistrement DNS (ou mise à jour DNS dynamique).")
	}
	switch {
	case a.Cert == nil:
		t.add("HTTPS (certificat)", "unknown", "non vérifié", "")
	case a.Cert.Status == "valid":
		t.add("HTTPS (certificat)", "ok", fmt.Sprintf("%s, %d jours restants", a.Cert.Issuer, a.Cert.DaysLeft), "")
	case a.Cert.Status == "expiring":
		t.add("HTTPS (certificat)", "warn", fmt.Sprintf("expire dans %d jours", a.Cert.DaysLeft), "")
	default:
		t.add("HTTPS (certificat)", "fail", a.Cert.Status+" "+a.Cert.Error, "Obtenez un certificat Let's Encrypt une fois le domaine joignable.")
	}
	ran := a.External != nil
	st, dt := "", ""
	if ran {
		st, dt = a.External.Status, a.External.Detail
	}
	extNode(t, "Accès depuis Internet ("+a.App.PublicHost+")", ran, st, dt, s)
	return t.nodes
}
