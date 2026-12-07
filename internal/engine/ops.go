package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/helpmeniger/pos-wan/internal/apps"
	"github.com/helpmeniger/pos-wan/internal/diag"
	"github.com/helpmeniger/pos-wan/internal/dnsmgr"
	"github.com/helpmeniger/pos-wan/internal/nat"
	"github.com/helpmeniger/pos-wan/internal/store"
)

// ---------- applications ----------

// SaveApp validates and stores an application, then reloads the proxy.
func (e *Engine) SaveApp(ctx context.Context, a *store.Application, actor string) error {
	if err := apps.Validate(a); err != nil {
		return err
	}
	if a.BlockedPaths == "" && a.ID == 0 {
		a.BlockedPaths = apps.DefaultBlockedPaths
	}
	action := "Modification de l'application"
	if a.ID == 0 {
		action = "Ajout de l'application"
	}
	err := e.Store.SaveApp(ctx, a)
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		err = errors.New("une application avec ce nom ou cette adresse publique existe déjà")
	}
	e.op(ctx, actor, "applications", action, a.Name, err, fmt.Sprintf("%s → %s (publiée: %v)", a.LocalURL, a.PublicHost, a.Enabled), nil)
	if err != nil {
		return err
	}
	return e.ReloadRoutes(ctx)
}

// SetAppPublished publishes or immediately unpublishes an application.
func (e *Engine) SetAppPublished(ctx context.Context, id int64, on bool, actor string) (*store.Application, error) {
	a, err := e.Store.GetApp(ctx, id)
	if err != nil {
		return nil, err
	}
	a.Enabled = on
	if on {
		a.HTTPS = true
		if err := apps.Validate(a); err != nil {
			return nil, err
		}
	}
	err = e.Store.SaveApp(ctx, a)
	action := "Dépublication immédiate"
	if on {
		action = "Publication sur Internet"
	}
	e.op(ctx, actor, "applications", action, a.Name, err, a.PublicHost, nil)
	if err != nil {
		return nil, err
	}
	return a, e.ReloadRoutes(ctx)
}

// DeleteApp removes the application record (the application files and its database are never touched).
func (e *Engine) DeleteApp(ctx context.Context, id int64, actor string) error {
	a, err := e.Store.GetApp(ctx, id)
	if err != nil {
		return err
	}
	err = e.Store.DeleteApp(ctx, id)
	e.op(ctx, actor, "applications", "Suppression de l'application du gestionnaire", a.Name, err, "fichiers et base de l'application conservés", nil)
	if err != nil {
		return err
	}
	return e.ReloadRoutes(ctx)
}

// TestApp runs the application checks only.
func (e *Engine) TestApp(ctx context.Context, id int64) (*diag.AppFacts, []diag.TreeNode, []*store.Finding, error) {
	s := e.Collect(ctx, CollectOptions{Kind: "app"})
	for _, f := range s.Apps {
		if f.App.ID == id {
			fs := diag.Analyze(&diag.Snapshot{Apps: []*diag.AppFacts{f}, Trees: s.Trees, Public: s.Public, Network: s.Network, KillSwitch: s.KillSwitch})
			return f, s.Trees[f.App.PublicHost], fs, nil
		}
	}
	return nil, nil, nil, store.ErrNotFound
}

// ---------- domains & DDNS ----------

// DomainInput is the payload to create/update a domain.
type DomainInput struct {
	ID           int64             `json:"id"`
	Name         string            `json:"name"`
	DDNSProvider string            `json:"ddns_provider"`
	DDNSConfig   dnsmgr.DDNSConfig `json:"ddns_config"`
	DDNSEnabled  bool              `json:"ddns_enabled"`
	Secret       string            `json:"secret"`
}

// SaveDomain stores a domain; the DDNS secret is encrypted.
func (e *Engine) SaveDomain(ctx context.Context, in *DomainInput, actor string) (*store.Domain, error) {
	name := strings.ToLower(strings.TrimSpace(in.Name))
	if !apps.ValidHost(name) {
		return nil, errors.New("nom de domaine invalide")
	}
	if in.DDNSProvider != "" {
		if _, ok := dnsmgr.Providers[in.DDNSProvider]; !ok {
			return nil, errors.New("fournisseur DNS dynamique inconnu")
		}
	}
	d := &store.Domain{ID: in.ID, Name: name}
	if in.ID != 0 {
		old, err := e.Store.GetDomain(ctx, in.ID)
		if err != nil {
			return nil, err
		}
		d = old
		d.Name = name
	}
	d.DDNSProvider, d.DDNSEnabled = in.DDNSProvider, in.DDNSEnabled && in.DDNSProvider != ""
	cfg, _ := json.Marshal(in.DDNSConfig)
	d.DDNSConfig = string(cfg)
	if in.Secret != "" {
		key := "ddns." + name
		if err := e.Vault.Put(ctx, key, []byte(in.Secret)); err != nil {
			return nil, err
		}
		d.DDNSSecret = key
	}
	if d.DDNSEnabled && d.DDNSSecret == "" {
		return nil, errors.New("le jeton ou mot de passe du fournisseur DNS dynamique est obligatoire")
	}
	err := e.Store.SaveDomain(ctx, d)
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		err = errors.New("ce domaine existe déjà")
	}
	e.op(ctx, actor, "dns", "Enregistrement du domaine", name, err, "DNS dynamique : "+in.DDNSProvider, nil)
	d.HasSecret = d.DDNSSecret != ""
	return d, err
}

// DeleteDomain removes a domain and its secret.
func (e *Engine) DeleteDomain(ctx context.Context, id int64, actor string) error {
	d, err := e.Store.GetDomain(ctx, id)
	if err != nil {
		return err
	}
	if d.DDNSSecret != "" {
		e.Vault.Delete(ctx, d.DDNSSecret)
	}
	err = e.Store.DeleteDomain(ctx, id)
	e.op(ctx, actor, "dns", "Suppression du domaine", d.Name, err, "", nil)
	return err
}

// CheckDomain verifies DNS records of a domain against the current public IP.
func (e *Engine) CheckDomain(ctx context.Context, id int64) (*dnsmgr.Check, error) {
	d, err := e.Store.GetDomain(ctx, id)
	if err != nil {
		return nil, err
	}
	pub := e.PublicIP.Detect(ctx)
	c := e.DNS.Verify(ctx, d.Name, pub.IPv4, pub.IPv6)
	d.LastCheck, d.Status, d.StatusDetail = time.Now(), c.Status, strings.Join(c.Problems, " ")
	e.Store.SaveDomain(ctx, d)
	e.Log.Info("dns", "Vérification DNS de "+d.Name, "statut", c.Status, "propagation", c.Propagation)
	return c, nil
}

// UpdateDDNS pushes the current public IP to the DDNS provider of a domain, then verifies the record.
func (e *Engine) UpdateDDNS(ctx context.Context, id int64, actor string) (string, error) {
	d, err := e.Store.GetDomain(ctx, id)
	if err != nil {
		return "", err
	}
	if d.DDNSProvider == "" || d.DDNSSecret == "" {
		return "", errors.New("aucun fournisseur DNS dynamique configuré pour ce domaine")
	}
	sec, err := e.Vault.Get(ctx, d.DDNSSecret)
	if err != nil {
		return "", fmt.Errorf("secret DNS dynamique illisible: %w", err)
	}
	var cfg dnsmgr.DDNSConfig
	json.Unmarshal([]byte(d.DDNSConfig), &cfg)
	pub := e.PublicIP.Detect(ctx)
	if pub.IPv4 == "" {
		return "", errors.New("adresse IP publique inconnue")
	}
	msg, err := e.DDNS.Update(ctx, d.DDNSProvider, cfg, string(sec), pub.IPv4, d.Name)
	if err == nil {
		d.LastIP = pub.IPv4
		d.LastCheck = time.Now()
		e.Store.SaveDomain(ctx, d)
	}
	e.op(ctx, actor, "dns", "Mise à jour DNS dynamique", d.Name, err, msg, nil)
	return msg, err
}

// ---------- certificates ----------

// ObtainCertificate requests a Let's Encrypt certificate for a published host.
func (e *Engine) ObtainCertificate(ctx context.Context, host, actor string) error {
	if _, ok := e.Proxy.Routes()[strings.ToLower(host)]; !ok {
		return errors.New("le nom doit correspondre à une application publiée")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	_, err := e.Proxy.ObtainCertificate(ctx, host)
	if err != nil {
		err = fmt.Errorf("%v — Let's Encrypt doit pouvoir joindre %s sur le port 80 ou 443 depuis Internet", err, host)
	}
	e.op(ctx, actor, "ssl", "Demande de certificat Let's Encrypt", host, err, "", nil)
	e.inspectCert(context.Background(), host)
	return err
}

// ---------- router ----------

// DiscoverRouter detects the router and its capabilities.
func (e *Engine) DiscoverRouter(ctx context.Context) (*nat.RouterInfo, nat.Analysis, []string, error) {
	ni, err := e.Net.Collect(ctx)
	if err != nil {
		return nil, nat.Analysis{}, nil, err
	}
	gw, lip := "", ni.LocalIP()
	if ni.Primary != nil {
		gw = ni.Primary.Gateway
	}
	info := e.Router.DiscoverAll(ctx, gw, lip)
	pub := e.PublicIP.Detect(ctx)
	var hops []string
	if info.WANIP == "" && e.TraceFn != nil {
		hops, _ = e.TraceFn(ctx)
	}
	an := nat.Classify(lip, info.WANIP, pub.IPv4, hops)
	mappings := []nat.Mapping{
		{ExternalPort: 80, InternalPort: e.HTTPPort, Description: "HTTP (Let's Encrypt, redirection HTTPS)"},
		{ExternalPort: 443, InternalPort: e.HTTPSPort, Description: "HTTPS"},
	}
	e.Log.Info("routeur", "Découverte du routeur", "upnp", info.UPnP.Available, "natpmp", info.NATPMP.Available, "pcp", info.PCP.Available, "nat", an.Type)
	return info, an, nat.ManualInstructions(info, lip, mappings), nil
}

// AddRouterMapping creates a custom mapping (database ports are refused).
func (e *Engine) AddRouterMapping(ctx context.Context, ext, internal int, actor string) (*MapSpec, error) {
	if !IsWindows() {
		return nil, ErrNotWindows
	}
	for _, p := range []int{ext, internal} {
		switch p {
		case 3306, 1433, 5432, 27017, 6379, 3389, 445, 135, 5985, 33060:
			return nil, fmt.Errorf("refus : le port %d (base de données ou administration) ne doit jamais être exposé à Internet", p)
		}
	}
	ni, err := e.Net.Collect(ctx)
	if err != nil || ni.Primary == nil {
		return nil, errors.New("carte réseau principale introuvable")
	}
	e.Router.DiscoverAll(ctx, ni.Primary.Gateway, ni.LocalIP())
	if _, _, err := e.Backup.Create(ctx, "avant-modification", fmt.Sprintf("redirection %d→%d", ext, internal)); err != nil {
		return nil, err
	}
	method, got, err := e.Router.AddMapping(ctx, ext, internal, ni.LocalIP(), fmt.Sprintf("MARWA Server Manager %d", ext), 0)
	spec := &MapSpec{Method: method, External: got, Internal: internal}
	e.op(ctx, actor, "routeur", "Création d'une redirection de port", fmt.Sprintf("%d→%s:%d", ext, ni.LocalIP(), internal), err, method, Rollback{Type: "router.delete", Maps: []MapSpec{*spec}})
	if err == nil {
		e.Store.UpsertPort(ctx, &store.PortRule{Port: internal, ExternalPort: got, Purpose: "redirection manuelle", RouterMethod: method, Status: "redirigé"})
	}
	return spec, err
}

// DeleteRouterMapping removes a mapping created via UPnP/PCP/NAT-PMP.
func (e *Engine) DeleteRouterMapping(ctx context.Context, method string, ext, internal int, actor string) error {
	if ni, err := e.Net.Collect(ctx); err == nil && ni.Primary != nil {
		e.Router.DiscoverAll(ctx, ni.Primary.Gateway, ni.LocalIP())
	}
	err := e.Router.DeleteMapping(ctx, method, ext, internal)
	e.op(ctx, actor, "routeur", "Suppression d'une redirection de port", fmt.Sprintf("%d (%s)", ext, method), err, "", nil)
	if err == nil {
		e.Store.ClearPortField(ctx, internal, "router_method")
	}
	return err
}

// RenewMappings re-creates the mappings previously authorized (leases of NAT-PMP/PCP and some UPnP routers expire).
func (e *Engine) RenewMappings(ctx context.Context) error {
	ps, err := e.Store.ListPorts(ctx)
	if err != nil {
		return err
	}
	var todo []*store.PortRule
	for _, p := range ps {
		if p.RouterMethod != "" && p.ExternalPort > 0 {
			todo = append(todo, p)
		}
	}
	if len(todo) == 0 {
		return nil
	}
	ni, err := e.Net.Collect(ctx)
	if err != nil || ni.Primary == nil {
		return errors.New("carte réseau principale introuvable")
	}
	info := e.Router.DiscoverAll(ctx, ni.Primary.Gateway, ni.LocalIP())
	if !info.AutoConfig {
		return errors.New("routeur injoignable en UPnP/PCP/NAT-PMP")
	}
	var errs []string
	for _, p := range todo {
		if info.UPnP.Available {
			if ok, _ := e.Router.HasMapping(ctx, p.ExternalPort, p.Port, ni.LocalIP()); ok {
				continue
			}
		}
		if _, _, err := e.Router.AddMapping(ctx, p.ExternalPort, p.Port, ni.LocalIP(), fmt.Sprintf("MARWA Server Manager %d", p.ExternalPort), 0); err != nil {
			errs = append(errs, err.Error())
		} else {
			e.Log.Info("routeur", "Redirection renouvelée", "externe", p.ExternalPort, "interne", p.Port)
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, " ; "))
	}
	return nil
}

// Alternative is a solution when direct access is impossible (CGNAT, blocked ports...).
type Alternative struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Advantages  []string `json:"advantages"`
	Limits      []string `json:"limits"`
	Steps       []string `json:"steps"`
}

// Alternatives returns the alternatives to direct publication.
func Alternatives() []Alternative {
	return []Alternative{
		{Name: "Demander une IP publique à l'opérateur", Description: "La plupart des opérateurs fournissent une IPv4 publique (fixe ou dynamique) sur demande ou en option.",
			Advantages: []string{"Solution la plus simple et la plus performante", "Aucun intermédiaire"}, Limits: []string{"Dépend de l'opérateur, parfois payant"},
			Steps: []string{"Contactez le service client et demandez la sortie du CGNAT / une « IP fixe »", "Redémarrez la box puis relancez le diagnostic"}},
		{Name: "VPS relais (point d'entrée)", Description: "Un petit serveur dans le cloud (VPS) possède une IP publique ; il relaie le trafic vers ce serveur via un tunnel chiffré WireGuard initié depuis le serveur local.",
			Advantages: []string{"Fonctionne derrière CGNAT, double NAT et ports filtrés", "IP publique fixe", "HTTPS toujours de bout en bout possible"},
			Limits:     []string{"Coût mensuel du VPS (quelques euros)", "Latence légèrement supérieure", "Un serveur supplémentaire à maintenir"},
			Steps:      []string{"Louez un VPS Linux", "Installez WireGuard sur le VPS et sur ce serveur (tunnel sortant, donc compatible CGNAT)", "Sur le VPS, redirigez les ports 80/443 vers l'IP WireGuard de ce serveur (iptables DNAT)", "Faites pointer le DNS vers l'IP du VPS", "La sonde MARWA peut être installée sur ce même VPS (marwa-server-manager probe-server)"}},
		{Name: "Tunnel inverse (reverse tunnel)", Description: "Un service de tunnel (ex. Cloudflare Tunnel) établit une connexion sortante depuis ce serveur et publie l'application sous un nom de domaine.",
			Advantages: []string{"Aucune redirection de port ni IP publique nécessaire", "Fonctionne derrière CGNAT", "Protection DDoS selon le fournisseur"},
			Limits:     []string{"Dépendance à un fournisseur tiers qui termine le TLS", "Conditions d'utilisation et limites du fournisseur", "Ne convient qu'au HTTP(S)"},
			Steps:      []string{"Créez un compte chez le fournisseur de tunnel et ajoutez votre domaine", "Installez son connecteur Windows", "Publiez l'adresse locale de l'application (ex. http://127.0.0.1/pos-marwa/public)"}},
		{Name: "VPN d'accès distant", Description: "Les utilisateurs se connectent d'abord à un VPN (WireGuard, OpenVPN, ou réseau maillé type Tailscale/ZeroTier) puis accèdent à l'application comme sur le réseau local.",
			Advantages: []string{"Très sécurisé : l'application n'est pas exposée publiquement", "Fonctionne derrière CGNAT (réseaux maillés)"},
			Limits:     []string{"Chaque utilisateur doit installer un client VPN", "Pas d'accès public pour des clients externes"},
			Steps:      []string{"Installez le serveur/agent VPN sur ce serveur", "Installez le client sur chaque poste distant", "Utilisez l'adresse VPN du serveur pour accéder à l'application"}},
	}
}

// ---------- dashboard ----------

// Dashboard is the summary shown on the home page.
type Dashboard struct {
	Overall        string    `json:"overall"`
	Hostname       string    `json:"hostname"`
	OS             string    `json:"os"`
	LocalIP        string    `json:"local_ip"`
	PublicIP       string    `json:"public_ip"`
	PublicIPv6     string    `json:"public_ipv6"`
	Internet       string    `json:"internet"`
	ExternalAccess string    `json:"external_access"`
	ExternalAt     time.Time `json:"external_at"`
	NAT            string    `json:"nat"`
	Apps           int       `json:"apps"`
	Published      int       `json:"published"`
	Domains        int       `json:"domains"`
	Ports          int       `json:"ports"`
	HTTPS          string    `json:"https"`
	CertsValid     int       `json:"certs_valid"`
	CertsTotal     int       `json:"certs_total"`
	Errors         int       `json:"errors"`
	Warnings       int       `json:"warnings"`
	LastDiagnostic time.Time `json:"last_diagnostic"`
	LastDiagID     int64     `json:"last_diagnostic_id"`
	Proxy          any       `json:"proxy"`
	KillSwitch     bool      `json:"kill_switch"`
	Platform       string    `json:"platform"`
	Version        string    `json:"version"`
	HTTPPort       int       `json:"http_port"`
	HTTPSPort      int       `json:"https_port"`
	Uptime         string    `json:"uptime"`
}

// Dashboard computes the dashboard.
func (e *Engine) Dashboard(ctx context.Context) *Dashboard {
	d := &Dashboard{Overall: "unknown", Internet: "unknown", ExternalAccess: "unknown", HTTPS: "unconfigured", Version: Version,
		Proxy: e.Proxy.Status(), KillSwitch: e.Proxy.Suspended(), HTTPPort: e.HTTPPort, HTTPSPort: e.HTTPSPort, Uptime: e.Uptime().Round(time.Second).String()}
	if IsWindows() {
		d.Platform = "windows"
	} else {
		d.Platform = "autre (développement)"
	}
	list, _ := e.Store.ListApps(ctx)
	d.Apps = len(list)
	for _, a := range list {
		if a.Enabled {
			d.Published++
		}
	}
	doms, _ := e.Store.ListDomains(ctx)
	d.Domains = len(doms)
	ps, _ := e.Store.ListPorts(ctx)
	d.Ports = len(ps)
	cs, _ := e.Store.ListCerts(ctx)
	for _, c := range cs {
		d.CertsTotal++
		if c.Status == "valid" {
			d.CertsValid++
		}
	}
	switch {
	case d.CertsTotal == 0:
		d.HTTPS = "unconfigured"
	case d.CertsValid == d.CertsTotal:
		d.HTTPS = "ok"
	case d.CertsValid > 0:
		d.HTTPS = "warning"
	default:
		d.HTTPS = "error"
	}
	if diagRec, err := e.Store.LatestDiagnostic(ctx, ""); err == nil {
		d.LastDiagnostic, d.LastDiagID, d.Overall = diagRec.FinishedAt, diagRec.ID, diagRec.Overall
		for _, f := range diagRec.Findings {
			if f.Status == "fixed" {
				continue
			}
			switch f.Severity {
			case diag.Error, diag.Critical:
				d.Errors++
			case diag.Warning:
				d.Warnings++
			}
		}
	}
	if s := e.Last(); s != nil {
		if s.System != nil {
			d.Hostname, d.OS = s.System.Hostname, s.System.Edition
		}
		d.LocalIP, d.PublicIP = s.LocalIP(), s.PublicIPv4()
		if s.Public != nil {
			d.PublicIPv6 = s.Public.IPv6
		}
		if s.Conn != nil {
			d.Internet = map[bool]string{true: "ok", false: "error"}[s.Conn.Online]
		}
		d.NAT = string(s.NAT.Type)
		if s.ExternalRan || s.Ext80 != nil {
			d.ExternalAccess = "unverified"
			if s.Ext80 != nil {
				d.ExternalAt = s.Ext80.CheckedAt
			}
			if (s.Ext80 != nil && s.Ext80.Status == "reachable") || (s.Ext443 != nil && s.Ext443.Status == "reachable") {
				d.ExternalAccess = "ok"
			} else if (s.Ext80 != nil && s.Ext80.Status == "unreachable") || (s.Ext443 != nil && s.Ext443.Status == "unreachable") {
				d.ExternalAccess = "error"
			}
		}
	}
	return d
}
