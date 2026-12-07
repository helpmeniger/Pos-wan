package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/helpmeniger/pos-wan/internal/diag"
	"github.com/helpmeniger/pos-wan/internal/netinfo"
	"github.com/helpmeniger/pos-wan/internal/store"
)

// Rollback describes how to revert an operation.
type Rollback struct {
	Type    string    `json:"type"` // firewall.remove, router.delete, network.dhcp, network.dns
	Name    string    `json:"name,omitempty"`
	Index   int       `json:"index,omitempty"`
	Servers []string  `json:"servers,omitempty"`
	Maps    []MapSpec `json:"maps,omitempty"`
}

// MapSpec is a created router mapping.
type MapSpec struct {
	Method   string `json:"method"`
	External int    `json:"external"`
	Internal int    `json:"internal"`
}

// FixOutcome is the verified result of an automatic repair.
type FixOutcome struct {
	FindingID   int64             `json:"finding_id"`
	FixID       string            `json:"fix_id"`
	Action      string            `json:"action"`
	OperationID int64             `json:"operation_id"`
	Executed    bool              `json:"executed"`
	Verified    bool              `json:"verified"`
	Status      string            `json:"status"` // fixed, failed, not_fixed
	Message     string            `json:"message"`
	Remaining   []*store.Finding  `json:"remaining,omitempty"`
}

// FixDescription returns what a fix will do (shown before authorization).
func FixDescription(fixID string) string {
	kind, arg, _ := strings.Cut(fixID, ":")
	switch kind {
	case "firewall.allow_proxy":
		return "Créer une règle entrante du pare-feu Windows (TCP) limitée à MARWA SERVER MANAGER pour les ports du reverse proxy."
	case "firewall.enable":
		return "Réactiver le pare-feu Windows sur tous les profils."
	case "firewall.block_db":
		return "Bloquer l'accès depuis Internet au port " + arg + " (le réseau local reste autorisé)."
	case "router.map":
		return "Créer les redirections de ports sur le routeur (UPnP/PCP/NAT-PMP) : externe 80 et 443 vers ce serveur."
	case "service.start":
		return "Démarrer le service Windows « " + arg + " » et le passer en démarrage automatique."
	case "network.static_ip":
		return "Fixer l'adresse IP locale actuelle en IP statique (sauvegarde préalable ; retour automatique en DHCP si la connexion est perdue)."
	case "network.dns":
		return "Configurer les serveurs DNS 1.1.1.1 et 8.8.8.8 sur la carte réseau principale (sauvegarde préalable)."
	case "proxy.start":
		return "Démarrer le reverse proxy intégré."
	case "ddns.update":
		return "Mettre à jour l'enregistrement DNS dynamique avec l'adresse IP publique actuelle."
	case "cert.obtain":
		return "Demander un certificat Let's Encrypt pour " + arg + "."
	}
	return fixID
}

// ApplyFix executes an authorized repair, then re-runs the relevant checks to verify it.
func (e *Engine) ApplyFix(ctx context.Context, findingID int64, actor string) (*FixOutcome, error) {
	f, err := e.Store.GetFinding(ctx, findingID)
	if err != nil {
		return nil, err
	}
	if !f.AutoFix || f.FixID == "" {
		return nil, errors.New("ce problème ne peut pas être corrigé automatiquement")
	}
	if f.Status == "fixed" {
		return &FixOutcome{FindingID: f.ID, FixID: f.FixID, Status: "fixed", Verified: true, Message: "déjà corrigé et vérifié"}, nil
	}
	out := &FixOutcome{FindingID: f.ID, FixID: f.FixID, Action: FixDescription(f.FixID)}
	execErr := e.ExecuteFix(ctx, f.FixID, actor, out)
	if execErr != nil {
		out.Status, out.Message = "failed", "Échec de la correction : "+execErr.Error()
		e.Store.UpdateFindingFix(ctx, f.ID, "failed", out.Message)
		return out, nil
	}
	out.Executed = true
	// Verification: collect again and check whether the same problem is still detected.
	opts := CollectOptions{Kind: "verify", Router: strings.HasPrefix(f.FixID, "router.")}
	s := e.Collect(ctx, opts)
	fs := diag.Analyze(s)
	still := false
	for _, x := range fs {
		if x.Code == f.Code && x.Component == f.Component && x.Severity != diag.Info {
			still = true
			out.Remaining = append(out.Remaining, x)
		}
	}
	out.Verified = !still
	if still {
		out.Status = "not_fixed"
		out.Message = "La correction a été appliquée mais le problème est toujours détecté lors de la vérification."
		e.Store.UpdateFindingFix(ctx, f.ID, "not_fixed", out.Message)
	} else {
		out.Status = "fixed"
		out.Message = "Correction appliquée et vérifiée : le problème n'est plus détecté."
		e.Store.UpdateFindingFix(ctx, f.ID, "fixed", out.Message+" ("+time.Now().Format("02/01/2006 15:04")+")")
	}
	e.setLast(s)
	e.Log.Info("réparation", out.Message, "correction", f.FixID, "probleme", f.Title)
	return out, nil
}

// ExecuteFix runs a fix (with backup and audit). Used by ApplyFix and by the monitoring service.
func (e *Engine) ExecuteFix(ctx context.Context, fixID, actor string, out *FixOutcome) error {
	e.opMu.Lock()
	defer e.opMu.Unlock()
	kind, arg, _ := strings.Cut(fixID, ":")
	needsWindows := kind != "proxy.start" && kind != "ddns.update" && kind != "cert.obtain"
	if needsWindows && !IsWindows() {
		return ErrNotWindows
	}
	switch kind {
	case "firewall.allow_proxy", "firewall.enable", "firewall.block_db", "router.map", "network.static_ip", "network.dns":
		bk := "avant-modification"
		if strings.HasPrefix(kind, "network.") {
			bk = "avant-reseau"
		}
		e.Backup.RestorePoint = e.Bool("network.restore_point")
		if _, _, err := e.Backup.Create(ctx, bk, FixDescription(fixID)); err != nil {
			return fmt.Errorf("sauvegarde préalable impossible, opération annulée: %w", err)
		}
	}
	var id int64
	var err error
	switch kind {
	case "firewall.allow_proxy":
		id, err = e.AllowProxyPorts(ctx, actor)
	case "firewall.enable":
		err = e.FW.EnableAllProfiles(ctx)
		id = e.op(ctx, actor, "pare-feu", "Réactivation du pare-feu", "tous les profils", err, "", nil)
	case "firewall.block_db":
		p, _ := strconv.Atoi(arg)
		var name string
		name, err = e.FW.BlockFromInternet(ctx, p, "port "+arg)
		id = e.op(ctx, actor, "pare-feu", "Blocage de l'accès Internet", "port "+arg, err, name, Rollback{Type: "firewall.remove", Name: name})
		if err == nil {
			e.Store.UpsertPort(ctx, &store.PortRule{Port: p, Purpose: "base de données — bloquée depuis Internet", FirewallRule: name, Status: "bloqué"})
		}
	case "router.map":
		id, err = e.MapRouterPorts(ctx, actor)
	case "service.start":
		err = e.Sys.StartService(ctx, arg, true)
		id = e.op(ctx, actor, "services", "Démarrage du service", arg, err, "démarrage automatique activé", nil)
	case "network.static_ip":
		id, err = e.ApplyStaticIP(ctx, actor)
	case "network.dns":
		id, err = e.SetPublicDNS(ctx, actor)
	case "proxy.start":
		err = e.Proxy.Start()
		id = e.op(ctx, actor, "proxy", "Démarrage du reverse proxy", fmt.Sprintf("%d/%d", e.HTTPPort, e.HTTPSPort), err, "", nil)
	case "ddns.update":
		did, _ := strconv.ParseInt(arg, 10, 64)
		_, err = e.UpdateDDNS(ctx, did, actor)
	case "cert.obtain":
		err = e.ObtainCertificate(ctx, arg, actor)
	default:
		err = fmt.Errorf("correction inconnue %q", fixID)
	}
	if out != nil {
		out.OperationID = id
	}
	return err
}

// AllowProxyPorts creates the firewall rule for the reverse proxy.
func (e *Engine) AllowProxyPorts(ctx context.Context, actor string) (int64, error) {
	name, err := e.FW.AllowInbound(ctx, []int{e.HTTPPort, e.HTTPSPort}, e.ExePath, "Reverse proxy HTTP/HTTPS")
	id := e.op(ctx, actor, "pare-feu", "Autorisation des ports du reverse proxy", fmt.Sprintf("TCP %d, %d", e.HTTPPort, e.HTTPSPort), err,
		"règle "+name+" limitée à "+e.ExePath, Rollback{Type: "firewall.remove", Name: name})
	if err == nil {
		for _, p := range []int{e.HTTPPort, e.HTTPSPort} {
			e.Store.UpsertPort(ctx, &store.PortRule{Port: p, Purpose: "reverse proxy", FirewallRule: name, Status: "autorisé"})
		}
	}
	return id, err
}

// MapRouterPorts creates the router port mappings (80 and 443).
func (e *Engine) MapRouterPorts(ctx context.Context, actor string) (int64, error) {
	ni, err := e.Net.Collect(ctx)
	if err != nil || ni.Primary == nil {
		return 0, errors.New("carte réseau principale introuvable")
	}
	info := e.Router.DiscoverAll(ctx, ni.Primary.Gateway, ni.LocalIP())
	if !info.AutoConfig {
		return 0, errors.New("le routeur ne permet pas la configuration automatique : suivez les instructions manuelles")
	}
	var done []MapSpec
	var errs []string
	for _, m := range [][2]int{{80, e.HTTPPort}, {443, e.HTTPSPort}} {
		method, ext, err := e.Router.AddMapping(ctx, m[0], m[1], ni.LocalIP(), fmt.Sprintf("MARWA Server Manager %d", m[0]), 0)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%d: %v", m[0], err))
			continue
		}
		if ext != m[0] {
			errs = append(errs, fmt.Sprintf("le routeur a attribué le port externe %d au lieu de %d", ext, m[0]))
		}
		done = append(done, MapSpec{Method: method, External: ext, Internal: m[1]})
		e.Store.UpsertPort(ctx, &store.PortRule{Port: m[1], ExternalPort: ext, Purpose: "reverse proxy", RouterMethod: method, Status: "redirigé"})
	}
	var err2 error
	if len(errs) > 0 {
		err2 = errors.New(strings.Join(errs, " ; "))
	}
	var rb any
	if len(done) > 0 {
		rb = Rollback{Type: "router.delete", Maps: done}
	}
	id := e.op(ctx, actor, "routeur", "Création des redirections de ports", ni.LocalIP(), err2, fmt.Sprintf("%v", done), rb)
	if len(done) > 0 && err2 != nil {
		// partial success: the rollback must still be possible
		b, _ := json.Marshal(rb)
		e.Store.AddOperation(ctx, &store.Operation{Actor: actor, Category: "routeur", Action: "Redirections partiellement créées", Target: ni.LocalIP(), Status: "partiel", Rollback: string(b)})
	}
	return id, err2
}

// ApplyStaticIP converts the current DHCP configuration into a static one, with automatic rollback on loss of connectivity.
func (e *Engine) ApplyStaticIP(ctx context.Context, actor string) (int64, error) {
	ni, err := e.Net.Collect(ctx)
	if err != nil || ni.Primary == nil {
		return 0, errors.New("carte réseau principale introuvable")
	}
	p := ni.Primary
	dns := p.DNS
	if len(dns) == 0 {
		dns = []string{p.Gateway}
	}
	cfg := &netinfo.StaticConfig{InterfaceIndex: p.Index, IP: ni.LocalIP(), PrefixLen: p.PrefixLen, Gateway: p.Gateway, DNS: dns}
	return e.applyStatic(ctx, cfg, actor)
}

// ApplyStaticConfig applies an explicit static configuration.
func (e *Engine) ApplyStaticConfig(ctx context.Context, cfg *netinfo.StaticConfig, actor string) (int64, error) {
	if !IsWindows() {
		return 0, ErrNotWindows
	}
	e.opMu.Lock()
	defer e.opMu.Unlock()
	e.Backup.RestorePoint = e.Bool("network.restore_point")
	if _, _, err := e.Backup.Create(ctx, "avant-reseau", "IP statique "+cfg.IP); err != nil {
		return 0, fmt.Errorf("sauvegarde préalable impossible, opération annulée: %w", err)
	}
	return e.applyStatic(ctx, cfg, actor)
}

func (e *Engine) applyStatic(ctx context.Context, cfg *netinfo.StaticConfig, actor string) (int64, error) {
	if err := cfg.Validate(); err != nil {
		return 0, err
	}
	err := e.Net.ApplyStatic(ctx, cfg)
	if err == nil {
		time.Sleep(3 * time.Second)
		c := e.Tester.Test(ctx, cfg.Gateway, false)
		if !c.Online {
			rerr := e.Net.RestoreDHCP(ctx, cfg.InterfaceIndex)
			err = fmt.Errorf("connexion perdue après le passage en IP statique : retour automatique en DHCP (%v)", rerr)
		}
	}
	id := e.op(ctx, actor, "réseau", "Configuration IP statique", fmt.Sprintf("%s/%d via %s", cfg.IP, cfg.PrefixLen, cfg.Gateway), err,
		"DNS "+strings.Join(cfg.DNS, ", "), Rollback{Type: "network.dhcp", Index: cfg.InterfaceIndex})
	return id, err
}

// SetPublicDNS configures public DNS resolvers on the primary interface.
func (e *Engine) SetPublicDNS(ctx context.Context, actor string) (int64, error) {
	ni, err := e.Net.Collect(ctx)
	if err != nil || ni.Primary == nil {
		return 0, errors.New("carte réseau principale introuvable")
	}
	old := ni.Primary.DNS
	err = e.Net.SetDNS(ctx, ni.Primary.Index, []string{"1.1.1.1", "8.8.8.8"})
	return e.op(ctx, actor, "réseau", "Configuration des serveurs DNS", "1.1.1.1, 8.8.8.8", err, "anciens : "+strings.Join(old, ", "),
		Rollback{Type: "network.dns", Index: ni.Primary.Index, Servers: old}), err
}

// RollbackOperation reverts an operation using its rollback data.
func (e *Engine) RollbackOperation(ctx context.Context, id int64, actor string) error {
	o, err := e.Store.GetOperation(ctx, id)
	if err != nil {
		return err
	}
	if o.RolledBack {
		return errors.New("opération déjà annulée")
	}
	if o.Rollback == "" {
		return errors.New("aucun retour arrière n'est disponible pour cette opération")
	}
	var rb Rollback
	if err := json.Unmarshal([]byte(o.Rollback), &rb); err != nil {
		return err
	}
	e.opMu.Lock()
	defer e.opMu.Unlock()
	switch rb.Type {
	case "firewall.remove":
		err = e.FW.RemoveRule(ctx, rb.Name)
		if err == nil {
			ports, _ := e.Store.ListPorts(ctx)
			for _, p := range ports {
				if p.FirewallRule == rb.Name {
					e.Store.ClearPortField(ctx, p.Port, "firewall_rule")
				}
			}
		}
	case "router.delete":
		if ni, cerr := e.Net.Collect(ctx); cerr == nil && ni.Primary != nil {
			e.Router.DiscoverAll(ctx, ni.Primary.Gateway, ni.LocalIP())
		}
		var errs []string
		for _, m := range rb.Maps {
			if derr := e.Router.DeleteMapping(ctx, m.Method, m.External, m.Internal); derr != nil {
				errs = append(errs, derr.Error())
			} else {
				e.Store.ClearPortField(ctx, m.Internal, "router_method")
			}
		}
		if len(errs) > 0 {
			err = errors.New(strings.Join(errs, " ; "))
		}
	case "network.dhcp":
		err = e.Net.RestoreDHCP(ctx, rb.Index)
	case "network.dns":
		if len(rb.Servers) == 0 {
			err = e.Net.ResetDNS(ctx, rb.Index)
		} else {
			err = e.Net.SetDNS(ctx, rb.Index, rb.Servers)
		}
	default:
		err = fmt.Errorf("type de retour arrière inconnu %q", rb.Type)
	}
	if err == nil {
		e.Store.MarkRolledBack(ctx, id)
	}
	e.op(ctx, actor, "retour arrière", "Annulation de l'opération #"+strconv.FormatInt(id, 10), o.Action, err, "", nil)
	return err
}
