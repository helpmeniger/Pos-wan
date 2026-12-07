package diag

import (
	"fmt"
	"sort"
	"strings"

	"github.com/helpmeniger/pos-wan/internal/certs"
	"github.com/helpmeniger/pos-wan/internal/external"
	"github.com/helpmeniger/pos-wan/internal/firewall"
	"github.com/helpmeniger/pos-wan/internal/ipx"
	"github.com/helpmeniger/pos-wan/internal/nat"
	"github.com/helpmeniger/pos-wan/internal/ports"
	"github.com/helpmeniger/pos-wan/internal/store"
)

// Severity levels.
const (
	Info     = "info"
	Warning  = "warning"
	Error    = "error"
	Critical = "critical"
)

var sevRank = map[string]int{Info: 0, Warning: 1, Error: 2, Critical: 3}

// Rank returns the numeric rank of a severity.
func Rank(s string) int { return sevRank[s] }

type builder struct{ out []*store.Finding }

func (b *builder) add(code, sev, comp, title, cause, result, solution, fix string) {
	b.out = append(b.out, &store.Finding{Code: code, Severity: sev, Component: comp, Title: title, Cause: cause,
		Result: result, Solution: solution, AutoFix: fix != "", FixID: fix, Status: "open"})
}

// Analyze produces findings from a snapshot.
func Analyze(s *Snapshot) []*store.Finding {
	b := &builder{}
	analyzeSystem(s, b)
	analyzeNetwork(s, b)
	analyzeInternet(s, b)
	analyzeProxyAndPorts(s, b)
	analyzeFirewall(s, b)
	analyzeRouter(s, b)
	for _, a := range s.Apps {
		analyzeApp(s, a, b)
	}
	analyzeExternal(s, b)
	sort.SliceStable(b.out, func(i, j int) bool { return Rank(b.out[i].Severity) > Rank(b.out[j].Severity) })
	return b.out
}

// Overall returns the global state: ok, warning, error, critical.
func Overall(fs []*store.Finding) string {
	max := 0
	for _, f := range fs {
		if f.Status == "fixed" {
			continue
		}
		if r := Rank(f.Severity); r > max {
			max = r
		}
	}
	switch max {
	case 3:
		return Critical
	case 2:
		return Error
	case 1:
		return Warning
	}
	return "ok"
}

// Summary counts findings by severity.
func Summary(fs []*store.Finding) string {
	c := map[string]int{}
	for _, f := range fs {
		c[f.Severity]++
	}
	return fmt.Sprintf("%d critique(s), %d erreur(s), %d avertissement(s), %d information(s)", c[Critical], c[Error], c[Warning], c[Info])
}

func analyzeSystem(s *Snapshot, b *builder) {
	const comp = "Ordinateur"
	if s.System == nil {
		b.add("SYS_COLLECT_FAILED", Error, comp, "Diagnostic système impossible", "Les informations Windows n'ont pas pu être lues (WMI/CIM ou PowerShell indisponible).",
			s.SystemErr, "Vérifiez le service « Infrastructure de gestion Windows » (Winmgmt) et relancez le diagnostic en administrateur.", "")
		return
	}
	i := s.System
	if i.Platform == "windows" {
		if !i.Supported {
			b.add("SYS_UNSUPPORTED", Critical, comp, "Version de Windows non prise en charge", "MARWA SERVER MANAGER requiert Windows 10/11 64 bits ou Windows Server 2016 à 2025.",
				fmt.Sprintf("%s (build %d, %s)", i.OSCaption, i.Build, i.Arch), "Mettez à niveau le système vers une version prise en charge.", "")
		} else {
			b.add("SYS_OK", Info, comp, "Système d'exploitation pris en charge", "", fmt.Sprintf("%s — %s, build %d, %s", i.Edition, i.OSCaption, i.Build, i.Arch), "", "")
		}
		if !i.IsAdmin {
			b.add("SYS_NOT_ADMIN", Error, comp, "Droits administrateur absents", "Le moteur ne s'exécute pas avec des droits administrateur : pare-feu, réseau et services ne peuvent pas être configurés.",
				"Processus non élevé", "Installez le service MARWA SERVER MANAGER (il s'exécute en compte système) ou lancez l'application « en tant qu'administrateur ».", "")
		}
	} else {
		b.add("SYS_NOT_WINDOWS", Warning, comp, "Plate-forme non Windows", "Le logiciel est exécuté hors de Windows (mode développement).", i.Note,
			"Exécutez MARWA SERVER MANAGER sur le serveur Windows à publier.", "")
	}
	if i.RebootPending {
		b.add("SYS_REBOOT_PENDING", Warning, comp, "Redémarrage en attente", "Des mises à jour ou modifications système attendent un redémarrage ; certains changements réseau peuvent ne pas s'appliquer.",
			strings.Join(i.RebootReasons, ", "), "Planifiez un redémarrage du serveur en dehors des heures d'utilisation.", "")
	}
	if i.RAMTotalMB > 0 {
		if i.RAMTotalMB < 3800 {
			b.add("SYS_LOW_RAM", Warning, comp, "Mémoire vive limitée", "Moins de 4 Go de RAM : les performances d'un serveur web + base de données peuvent être insuffisantes.",
				fmt.Sprintf("%d Mo installés", i.RAMTotalMB), "Ajoutez de la mémoire (8 Go recommandés).", "")
		}
		if used := i.RAMUsedPct(); used > 92 {
			b.add("SYS_RAM_SATURATED", Warning, comp, "Mémoire vive saturée", "Les applications consomment presque toute la mémoire.",
				fmt.Sprintf("%.0f %% utilisés", used), "Fermez les programmes inutiles ou augmentez la RAM.", "")
		}
	}
	for _, d := range i.Disks {
		switch {
		case d.FreePct < 5:
			b.add("SYS_DISK_CRITICAL", Critical, comp, "Espace disque critique sur "+d.Drive, "Un disque plein bloque les bases de données et les journaux.",
				fmt.Sprintf("%.1f Go libres sur %.1f Go (%.0f %%)", d.FreeGB, d.SizeGB, d.FreePct), "Libérez de l'espace immédiatement (journaux, sauvegardes anciennes, fichiers temporaires).", "")
		case d.FreePct < 15:
			b.add("SYS_DISK_LOW", Warning, comp, "Espace disque faible sur "+d.Drive, "Moins de 15 % d'espace libre.",
				fmt.Sprintf("%.1f Go libres (%.0f %%)", d.FreeGB, d.FreePct), "Prévoyez un nettoyage ou un disque supplémentaire.", "")
		}
	}
	for _, p := range i.PhysicalDisks {
		if p.Health != "" && !strings.EqualFold(p.Health, "Healthy") {
			b.add("SYS_DISK_HEALTH", Critical, comp, "Disque physique en mauvais état : "+p.Name, "Le contrôleur signale un état de santé dégradé.",
				fmt.Sprintf("Santé : %s, état : %s", p.Health, p.Status), "Sauvegardez immédiatement les données et remplacez le disque.", "")
		}
	}
	if i.CPULoad > 90 {
		b.add("SYS_CPU_HIGH", Warning, comp, "Processeur très sollicité", "Charge processeur élevée au moment du diagnostic.",
			fmt.Sprintf("%.0f %%", i.CPULoad), "Identifiez le processus consommateur dans le Gestionnaire des tâches.", "")
	}
	if i.Platform == "windows" {
		if sv := i.Service("MpsSvc"); sv != nil && !strings.EqualFold(sv.Status, "Running") {
			b.add("SYS_FIREWALL_SERVICE", Critical, "Pare-feu Windows", "Service Pare-feu Windows arrêté", "Le service MpsSvc est arrêté : le serveur n'est plus protégé.",
				"État : "+sv.Status, "Démarrez le service « Pare-feu Windows Defender ».", "service.start:MpsSvc")
		}
	}
}

func analyzeNetwork(s *Snapshot, b *builder) {
	const comp = "Réseau local"
	if s.Network == nil {
		b.add("NET_COLLECT_FAILED", Error, comp, "Configuration réseau illisible", "Les cmdlets réseau de Windows n'ont pas répondu.", s.NetworkErr, "Relancez le diagnostic en administrateur.", "")
		return
	}
	p := s.Network.Primary
	if p == nil {
		b.add("NET_NO_ADAPTER", Critical, comp, "Aucune carte réseau connectée avec passerelle", "Aucune interface ne dispose d'une adresse IP et d'une passerelle par défaut.",
			fmt.Sprintf("%d interface(s) détectée(s)", len(s.Network.Adapters)), "Vérifiez le câble/Wi-Fi et la configuration IP de la carte réseau.", "")
		return
	}
	ip := s.Network.LocalIP()
	b.add("NET_OK", Info, comp, "Carte réseau principale", "", fmt.Sprintf("%s — IP %s/%d, passerelle %s, DNS %s, %s, débit du lien %s",
		p.Name, ip, p.PrefixLen, p.Gateway, strings.Join(p.DNS, ", "), map[bool]string{true: "DHCP", false: "IP statique"}[p.DHCP], p.LinkSpeed), "", "")
	if ipx.Classify(ip) == ipx.ClassLinkLocal {
		b.add("NET_APIPA", Critical, comp, "Adresse IP automatique (169.254.x.x)", "La carte n'a pas obtenu d'adresse du serveur DHCP du routeur.", ip,
			"Vérifiez la connexion au routeur et le service DHCP de la box.", "")
	}
	if len(p.Duplicate) > 0 {
		b.add("NET_DUPLICATE_IP", Critical, comp, "Conflit d'adresse IP", "Un autre appareil du réseau utilise la même adresse IP.", strings.Join(p.Duplicate, ", "),
			"Attribuez une adresse unique à ce serveur (réservation DHCP sur le routeur recommandée).", "")
	}
	if p.Gateway != "" && p.PrefixLen > 0 && !netinfoSameSubnet(ip, p.Gateway, p.PrefixLen) {
		b.add("NET_GATEWAY_SUBNET", Error, comp, "Mauvaise passerelle", "La passerelle n'appartient pas au sous-réseau de l'adresse IP.",
			fmt.Sprintf("IP %s/%d, passerelle %s", ip, p.PrefixLen, p.Gateway), "Corrigez la passerelle (adresse du routeur) dans la configuration IP.", "")
	}
	if s.Conn != nil {
		c := s.Conn
		if p.Gateway != "" && !c.GatewayReach {
			b.add("NET_GATEWAY_UNREACHABLE", Error, comp, "Passerelle injoignable", "Le routeur ne répond pas (ou bloque le ping).", "Passerelle "+p.Gateway,
				"Vérifiez le routeur et le câblage.", "")
		}
		if len(p.DNS) == 0 {
			b.add("NET_NO_DNS", Error, comp, "Aucun serveur DNS configuré", "Sans DNS, les noms de domaine ne peuvent pas être résolus.", "",
				"Configurer les serveurs DNS publics 1.1.1.1 et 8.8.8.8 (sauvegarde préalable).", "network.dns")
		} else if !c.DNSWorks && c.Online {
			b.add("NET_DNS_FAIL", Error, comp, "DNS incorrect", "Les serveurs DNS configurés ne résolvent pas les noms alors qu'Internet est joignable.",
				"Serveurs : "+strings.Join(p.DNS, ", "), "Configurer les serveurs DNS publics 1.1.1.1 et 8.8.8.8 (sauvegarde préalable).", "network.dns")
		}
		if !c.Online {
			b.add("NET_OFFLINE", Critical, "Connexion Internet", "Pas de connexion Internet", "Aucune connexion sortante n'aboutit.", strings.Join(c.Errors, " ; "),
				"Vérifiez la box/routeur et l'abonnement Internet.", "")
		} else {
			if c.LossPct > 10 {
				b.add("NET_PACKET_LOSS", Warning, "Connexion Internet", "Connexion instable", "Une partie des connexions de test échoue.",
					fmt.Sprintf("%.0f %% d'échecs, latence %.0f ms, gigue %.0f ms", c.LossPct, c.LatencyMs, c.JitterMs), "Vérifiez la qualité de la ligne et privilégiez une connexion filaire.", "")
			}
			if c.LatencyMs > 150 {
				b.add("NET_HIGH_LATENCY", Warning, "Connexion Internet", "Latence élevée", "Temps de réponse élevé vers Internet.", fmt.Sprintf("%.0f ms", c.LatencyMs),
					"Vérifiez la charge de la ligne (téléchargements, sauvegardes).", "")
			}
			if c.DownloadMbps > 0 && c.DownloadMbps < 2 {
				b.add("NET_LOW_BANDWIDTH", Warning, "Connexion Internet", "Débit faible", "Le débit mesuré est faible pour un serveur.", fmt.Sprintf("%.1f Mbit/s", c.DownloadMbps), "Envisagez une offre plus rapide.", "")
			}
		}
	}
	if p.DHCP {
		b.add("NET_DHCP", Warning, comp, "Adresse IP locale attribuée par DHCP", "L'adresse locale peut changer après un redémarrage : les redirections de ports du routeur pointeraient alors vers une mauvaise machine.",
			"IP actuelle "+ip+" (DHCP)", "Recommandé : réserver "+ip+" pour ce serveur dans le routeur (bail DHCP statique). Correction automatique possible : fixer l'adresse actuelle en IP statique (configuration sauvegardée, retour arrière possible).", "network.static_ip")
	}
}

func netinfoSameSubnet(ip, gw string, prefix int) bool {
	return sameSubnet(ip, gw, prefix)
}

func analyzeInternet(s *Snapshot, b *builder) {
	const comp = "Internet / adresse publique"
	if s.Public == nil || s.Public.IPv4 == "" {
		if s.Conn == nil || s.Conn.Online {
			b.add("INET_NO_PUBLIC_IP", Critical, comp, "Adresse IP publique non détectée", "Les services de détection n'ont pas répondu.",
				strings.Join(publicErrors(s), " ; "), "Vérifiez la connexion Internet et un éventuel proxy/pare-feu sortant.", "")
		}
		return
	}
	pub := s.Public
	b.add("INET_PUBLIC_IP", Info, comp, "Adresse IP publique", "", fmt.Sprintf("IPv4 %s (%s), confirmée par %d/%d services%s", pub.IPv4,
		ipx.Describe(pub.IPv4Class), pub.IPv4Agree, pub.IPv4Sources, v6txt(pub.IPv6)), "", "")
	if pub.IPv4Sources > 1 && pub.IPv4Agree < pub.IPv4Sources {
		b.add("INET_PUBLIC_DISAGREE", Warning, comp, "Adresses publiques divergentes", "Les services ne voient pas tous la même adresse : équilibrage multi-lignes, proxy ou CGNAT.",
			fmt.Sprintf("%v", pub.Answers), "Vérifiez la présence de plusieurs connexions Internet ou d'un proxy.", "")
	}
	switch s.NAT.Type {
	case nat.TypeCGNAT:
		b.add("NAT_CGNAT", Critical, "Opérateur (CGNAT)", "CGNAT détecté : adresse publique partagée", "L'opérateur partage une même adresse publique entre plusieurs abonnés ; aucune redirection de port n'est possible depuis votre routeur.",
			s.NAT.Explanation, "Demandez à votre opérateur une adresse IPv4 publique (souvent gratuite ou en option « IP fixe »), ou utilisez une solution alternative (VPN, tunnel inverse, VPS relais) décrite dans « Routeur et ports ».", "")
	case nat.TypeDoubleNAT:
		b.add("NAT_DOUBLE", Error, "Routeur", "Double NAT détecté", "Deux équipements font de la traduction d'adresses : il faudrait rediriger les ports sur les deux.",
			s.NAT.Explanation, "Mettez la box de l'opérateur en mode « bridge » ou placez votre routeur en DMZ de la box, puis configurez la redirection sur votre routeur. À défaut, configurez la redirection sur les deux équipements.", "")
	case nat.TypeUnknown:
		b.add("NAT_UNKNOWN", Warning, "Routeur", "Situation NAT indéterminée", "Le routeur ne fournit pas son adresse WAN.", s.NAT.Explanation,
			"Le test d'accès depuis Internet permettra de conclure.", "")
	case nat.TypeDirect:
		b.add("NAT_DIRECT", Info, "Routeur", "Adresse publique directe", "", s.NAT.Explanation, "", "")
	case nat.TypeNAT:
		b.add("NAT_SIMPLE", Info, "Routeur", "NAT simple", "", s.NAT.Explanation, "", "")
	}
	if s.IPHistoryDays >= 2 {
		if s.IPChanges30d > 0 {
			hasDDNS := false
			for _, a := range s.Published() {
				if a.DomainDDNS {
					hasDDNS = true
				}
			}
			sev := Warning
			sol := "Une mise à jour DNS dynamique est configurée : l'IP sera mise à jour automatiquement."
			if !hasDDNS {
				sev = Error
				sol = "Configurez un fournisseur DNS dynamique (Domaines et DNS) ou demandez une IP fixe à l'opérateur."
			}
			b.add("INET_IP_DYNAMIC", sev, comp, "Adresse IP publique dynamique", "L'adresse publique a changé récemment : les enregistrements DNS doivent suivre.",
				fmt.Sprintf("%d changement(s) sur 30 jours", s.IPChanges30d), sol, "")
		}
	} else {
		b.add("INET_IP_STABILITY_UNKNOWN", Info, comp, "Stabilité de l'IP publique en cours d'observation", "L'historique est trop court pour savoir si l'adresse est fixe.",
			"La surveillance enregistre chaque changement d'adresse.", "Si votre offre ne comprend pas d'IP fixe, configurez un DNS dynamique.", "")
	}
}

func v6txt(v6 string) string {
	if v6 == "" {
		return ", pas d'IPv6 publique"
	}
	return ", IPv6 " + v6
}

func publicErrors(s *Snapshot) []string {
	if s.Public == nil {
		return nil
	}
	return s.Public.Errors
}

func analyzeProxyAndPorts(s *Snapshot, b *builder) {
	pub := s.Published()
	px := s.Proxy
	if len(pub) > 0 && !px.Running {
		b.add("PROXY_NOT_RUNNING", Critical, "Reverse proxy", "Reverse proxy arrêté", "Le reverse proxy intégré ne fonctionne pas : aucune application ne peut être servie.",
			strings.TrimSpace(px.HTTPError+" "+px.HTTPSError), "Démarrer le reverse proxy.", "proxy.start")
	}
	for _, e := range []struct {
		port       int
		err, label string
	}{{s.HTTPPort, px.HTTPError, "HTTP"}, {s.HTTPSPort, px.HTTPSError, "HTTPS"}} {
		if e.err == "" {
			continue
		}
		owners := ports.Owners(s.Listeners, e.port)
		who := "processus inconnu"
		if len(owners) > 0 {
			who = ports.Describe(owners[0])
		}
		b.add("PROXY_PORT_CONFLICT", Error, "Ports", fmt.Sprintf("Port %d déjà utilisé", e.port), fmt.Sprintf("Le port %s %d est occupé par %s.", e.label, e.port, who), e.err,
			"Dans Paramètres, choisissez un autre port interne pour le reverse proxy (ex. 8880/8443) : le routeur traduira les ports 80/443 externes vers ces ports.", "")
	}
	if s.HTTPPort != 80 || s.HTTPSPort != 443 {
		b.add("PROXY_ALT_PORTS", Info, "Ports", "Ports internes alternatifs", fmt.Sprintf("Les ports 80/443 de la machine sont utilisés par un autre serveur web (%s) ; le reverse proxy écoute sur %d/%d.", ownersOf(s, 80, 443), s.HTTPPort, s.HTTPSPort),
			fmt.Sprintf("Redirections nécessaires : externe 80 → interne %d, externe 443 → interne %d.", s.HTTPPort, s.HTTPSPort), "Aucune action : la redirection de ports du routeur effectue la traduction.", "")
	}
	// Databases and sensitive services exposed to the network.
	for _, l := range s.Listeners {
		name, db := firewall.DatabasePorts[l.Port]
		if !db || !l.Exposed() {
			continue
		}
		exposed := s.Firewall != nil && len(s.Firewall.ExposingRules(l.Port)) > 0 && !s.Firewall.HasOurBlock(l.Port)
		if exposed {
			b.add("PORT_DB_EXPOSED", Critical, "Sécurité", fmt.Sprintf("Base de données %s exposée (port %d)", name, l.Port),
				"Le serveur de base de données écoute sur toutes les interfaces et une règle du pare-feu l'autorise depuis n'importe quelle adresse.",
				ruleNames(s.Firewall.ExposingRules(l.Port)), "Bloquer l'accès depuis Internet à ce port (le réseau local reste autorisé). Une base de données ne doit jamais être exposée à Internet.",
				fmt.Sprintf("firewall.block_db:%d", l.Port))
		} else if s.Firewall != nil && !s.Firewall.HasOurBlock(l.Port) {
			b.add("PORT_DB_LISTEN_ALL", Info, "Sécurité", fmt.Sprintf("%s écoute sur toutes les interfaces (port %d)", name, l.Port),
				"Aucune règle n'autorise l'accès externe : le pare-feu le bloque.", ports.Describe(l), "Pour plus de sécurité, configurez « bind-address = 127.0.0.1 » si seul ce serveur utilise la base.", "")
		}
	}
	if s.Firewall != nil {
		for port, name := range firewall.SensitivePorts {
			if rs := s.Firewall.ExposingRules(port); len(rs) > 0 && hasListener(s, port) {
				b.add("PORT_SENSITIVE_EXPOSED", Warning, "Sécurité", fmt.Sprintf("%s ouvert à toutes les adresses (port %d)", name, port),
					"Ce service d'administration est autorisé depuis n'importe quelle adresse par le pare-feu.", ruleNames(rs),
					"Ne redirigez jamais ce port sur le routeur ; utilisez un VPN pour l'administration à distance.", "")
			}
		}
	}
}

func ownersOf(s *Snapshot, ps ...int) string {
	var w []string
	for _, p := range ps {
		for _, o := range ports.Owners(s.Listeners, p) {
			w = append(w, fmt.Sprintf("%d: %s", p, ports.Describe(o)))
			break
		}
	}
	if len(w) == 0 {
		return "occupés au démarrage"
	}
	return strings.Join(w, ", ")
}

func hasListener(s *Snapshot, port int) bool { return len(ports.Owners(s.Listeners, port)) > 0 }

func ruleNames(rs []firewall.Rule) string {
	var n []string
	for _, r := range rs {
		n = append(n, r.Display)
	}
	return "Règle(s) : " + strings.Join(n, ", ")
}

func analyzeFirewall(s *Snapshot, b *builder) {
	const comp = "Pare-feu Windows"
	if s.Firewall == nil {
		if s.FirewallErr != "" {
			b.add("FW_COLLECT_FAILED", Warning, comp, "État du pare-feu illisible", "Les cmdlets NetSecurity n'ont pas répondu.", s.FirewallErr, "Relancez en administrateur.", "")
		}
		return
	}
	for _, p := range s.Firewall.Profiles {
		if !p.Enabled {
			b.add("FW_PROFILE_DISABLED", Error, comp, "Pare-feu désactivé (profil "+p.Name+")", "Le pare-feu est désactivé : toutes les applications sont exposées.",
				"Profil "+p.Name+" désactivé", "Réactiver le pare-feu sur tous les profils (MARWA ne le désactive jamais ; seules les règles nécessaires sont ajoutées).", "firewall.enable")
			break
		}
	}
	if len(s.Published()) == 0 {
		return
	}
	var missing []int
	for _, p := range []int{s.HTTPPort, s.HTTPSPort} {
		if !s.Firewall.AllowsInbound(p, s.ExePath) {
			missing = append(missing, p)
		}
		if bl := s.Firewall.BlockingRules(p); len(bl) > 0 {
			b.add("FW_BLOCK_RULE", Error, comp, fmt.Sprintf("Règle de blocage sur le port %d", p), "Une règle de blocage (prioritaire) empêche les connexions entrantes.",
				ruleNames(bl), "Désactivez ou restreignez cette règle dans « Pare-feu Windows Defender avec fonctions avancées ».", "")
		}
	}
	if len(missing) > 0 {
		b.add("FW_RULE_MISSING", Error, comp, "Ports du reverse proxy non autorisés", "Aucune règle n'autorise les connexions entrantes vers le reverse proxy.",
			fmt.Sprintf("Ports %v fermés", missing), "Créer une règle entrante TCP limitée à MARWA SERVER MANAGER et aux ports nécessaires (principe du moindre privilège).", "firewall.allow_proxy")
	}
}

func analyzeRouter(s *Snapshot, b *builder) {
	const comp = "Routeur et ports"
	if len(s.Published()) == 0 || s.NAT.Type == nat.TypeDirect || s.NAT.Type == nat.TypeCGNAT {
		return
	}
	r := s.Router
	auto := r != nil && r.AutoConfig
	if r != nil && !auto {
		b.add("RT_NO_AUTOCONFIG", Warning, comp, "Configuration automatique du routeur impossible", "Le routeur ne répond ni en UPnP, ni en NAT-PMP, ni en PCP (fonctions absentes ou désactivées).",
			fmt.Sprintf("Passerelle %s, interface d'administration %s", r.Gateway, r.AdminURL),
			strings.Join(nat.ManualInstructions(r, s.LocalIP(), toMappings(s)), " "), "")
	}
	var missing []string
	for _, m := range s.Mappings {
		if m.Verified == "no" {
			missing = append(missing, fmt.Sprintf("%d→%d", m.External, m.Internal))
		}
	}
	if len(missing) > 0 {
		fix := ""
		sol := strings.Join(nat.ManualInstructions(r, s.LocalIP(), toMappings(s)), " ")
		if auto {
			fix = "router.map"
			sol = "Créer automatiquement les redirections via " + method(r) + " (après autorisation). " + sol
		}
		b.add("RT_MAPPING_MISSING", Error, comp, "Redirection de ports absente", "Le routeur ne redirige pas les ports nécessaires vers ce serveur.",
			"Manquant : "+strings.Join(missing, ", "), sol, fix)
	}
}

func method(r *nat.RouterInfo) string {
	switch {
	case r.UPnP.Available:
		return "UPnP"
	case r.PCP.Available:
		return "PCP"
	case r.NATPMP.Available:
		return "NAT-PMP"
	}
	return "-"
}

func toMappings(s *Snapshot) []nat.Mapping {
	var out []nat.Mapping
	for _, m := range s.Mappings {
		desc := "HTTP (Let's Encrypt et redirection HTTPS)"
		if m.External == 443 {
			desc = "HTTPS"
		}
		out = append(out, nat.Mapping{ExternalPort: m.External, InternalPort: m.Internal, InternalIP: s.LocalIP(), Protocol: "TCP", Description: desc})
	}
	return out
}

func analyzeApp(s *Snapshot, f *AppFacts, b *builder) {
	a := f.App
	comp := "Application " + a.Name
	if !f.LocalTCP {
		fix := ""
		sol := "Démarrez le serveur web/l'application et vérifiez le port " + fmt.Sprint(a.LocalPort) + "."
		if a.WindowsService != "" && f.ServiceStatus != "" && !strings.EqualFold(f.ServiceStatus, "Running") {
			fix = "service.start:" + a.WindowsService
			sol = "Démarrer le service Windows « " + a.WindowsService + " » et le configurer en démarrage automatique."
		}
		title := "Application arrêtée"
		if strings.Contains(strings.ToLower(f.App.Technology), "php") || a.LocalPort == 80 {
			title = "Serveur web arrêté"
		}
		b.add("APP_DOWN", Critical, comp, title, "Aucun service n'accepte les connexions sur "+a.LocalURL+".",
			fmt.Sprintf("Port %d fermé (%s)%s", a.LocalPort, f.LocalTCPError, svcTxt(a.WindowsService, f.ServiceStatus)), sol, fix)
	} else if f.Local != nil {
		if f.Local.Error != "" {
			b.add("APP_HTTP_ERROR", Error, comp, "L'application ne répond pas correctement", "Le port est ouvert mais la requête HTTP échoue (délai dépassé ou protocole différent).",
				f.Local.Error, "Vérifiez que l'application est un service HTTP et qu'elle n'est pas bloquée.", "")
		} else if f.Local.StatusCode >= 400 && f.Local.StatusCode != 401 {
			t, c, sol := ports.HTTPStatusMeaning(f.Local.StatusCode)
			b.add(fmt.Sprintf("APP_HTTP_%d", f.Local.StatusCode), Error, comp, t, c, fmt.Sprintf("GET %s → %d", a.LocalURL, f.Local.StatusCode), sol, "")
		} else {
			b.add("APP_LOCAL_OK", Info, comp, "Application opérationnelle en local", "", fmt.Sprintf("GET %s → %d en %.0f ms", a.LocalURL, f.Local.StatusCode, f.Local.LatencyMs), "", "")
		}
	}
	if f.DB != nil {
		switch {
		case !f.DB.Reachable:
			fix, sol := "", "Démarrez le serveur de base de données et vérifiez son port."
			if f.DBService != "" && !strings.EqualFold(f.DBServiceStat, "Running") {
				fix, sol = "service.start:"+f.DBService, "Démarrer le service « "+f.DBService+" » et le configurer en démarrage automatique."
			}
			b.add("APP_DB_DOWN", Critical, comp, "Base de données inaccessible", "Le serveur de base de données ne répond pas : l'application ne peut pas fonctionner.",
				fmt.Sprintf("%s %s:%d — %s", f.DB.Kind, f.DB.Host, f.DB.Port, f.DB.Error), sol, fix)
		case f.DB.Error != "":
			b.add("APP_DB_REFUSED", Error, comp, "Erreur de connexion à MySQL", "Le serveur de base de données répond mais refuse les connexions.", f.DB.Error,
				"Vérifiez les droits de l'utilisateur MySQL (hôte autorisé) et le nombre maximal de connexions.", "")
		}
	}
	if !a.Enabled {
		return
	}
	if s.KillSwitch {
		b.add("APP_SUSPENDED", Warning, comp, "Publication suspendue", "L'arrêt d'urgence des publications est activé.", "Toutes les applications répondent 503.", "Désactivez l'arrêt d'urgence dans « Sécurité ».", "")
	}
	if f.LocalTCP && f.Local != nil && f.Local.OK() && f.ViaProxy != 0 && (f.ViaProxy >= 500 || f.ViaProxy == 404) {
		b.add("APP_PROXY_ERROR", Error, comp, "Erreur de configuration du reverse proxy", "L'application répond en local mais pas à travers le reverse proxy.",
			fmt.Sprintf("Statut via le proxy : %d %s", f.ViaProxy, f.ViaProxyError), "Vérifiez l'adresse locale et l'option « conserver l'en-tête Host » de l'application.", "")
	}
	if strings.Contains(strings.ToLower(a.Technology), "laravel") || strings.EqualFold(a.Name, "POS MARWA") {
		b.add("APP_LARAVEL_PROXY", Info, comp, "Conseil Laravel derrière un reverse proxy", "Laravel doit faire confiance au reverse proxy pour générer des liens HTTPS.",
			"", "Dans l'application : définir APP_URL=https://"+a.PublicHost+" et autoriser le proxy local (TrustProxies : 127.0.0.1). MARWA ajoute déjà « upgrade-insecure-requests » et réécrit les redirections.", "")
	}
	if d := f.DNS; d != nil {
		fix := ""
		if f.DomainDDNS {
			fix = fmt.Sprintf("ddns.update:%d", f.DomainID)
		}
		switch d.Status {
		case "nxdomain":
			b.add("DNS_NXDOMAIN", Error, "Domaines et DNS", "Nom de domaine inexistant : "+a.PublicHost, "Aucun enregistrement DNS n'existe pour ce nom.", strings.Join(d.Problems, " "),
				"Créez un enregistrement A "+a.PublicHost+" → "+s.PublicIPv4()+" chez votre registraire, ou configurez un DNS dynamique.", fix)
		case "wrong_ip":
			b.add("DNS_WRONG_IP", Error, "Domaines et DNS", "DNS incorrect pour "+a.PublicHost, "L'enregistrement A ne pointe pas vers l'adresse publique du serveur.", strings.Join(d.Problems, " "),
				"Mettez à jour l'enregistrement A vers "+s.PublicIPv4()+".", fix)
		case "partial":
			b.add("DNS_PARTIAL", Warning, "Domaines et DNS", "Propagation DNS en cours pour "+a.PublicHost, "Certains résolveurs renvoient encore l'ancienne valeur.", strings.Join(d.Problems, " "),
				"Patientez (jusqu'au TTL de l'enregistrement, souvent moins d'une heure).", "")
		case "aaaa_mismatch":
			b.add("DNS_AAAA", Error, "Domaines et DNS", "Enregistrement IPv6 (AAAA) incorrect pour "+a.PublicHost, "Les clients IPv6 sont dirigés vers une mauvaise adresse.", strings.Join(d.Problems, " "),
				"Supprimez ou corrigez l'enregistrement AAAA.", "")
		case "ok":
			b.add("DNS_OK", Info, "Domaines et DNS", "DNS correct pour "+a.PublicHost, "", fmt.Sprintf("%s → %s (propagation %.0f %%)", a.PublicHost, d.ExpectedV4, d.Propagation), "", "")
		}
	}
	if c := f.Cert; c != nil {
		switch c.Status {
		case "valid":
			b.add("TLS_OK", Info, "Certificats SSL", "Certificat HTTPS valide pour "+a.PublicHost, "", certs.Describe(c), "", "")
		case "expiring":
			b.add("TLS_EXPIRING", Warning, "Certificats SSL", "Certificat bientôt expiré pour "+a.PublicHost, "Le renouvellement automatique (30 jours avant l'échéance) n'a pas abouti.", certs.Describe(c),
				"Vérifiez que le port 80 ou 443 est accessible depuis Internet (Let's Encrypt doit joindre le serveur), puis demandez le renouvellement.", "cert.obtain:"+a.PublicHost)
		case "expired":
			b.add("TLS_EXPIRED", Critical, "Certificats SSL", "Certificat SSL expiré pour "+a.PublicHost, "Les navigateurs bloquent l'accès.", certs.Describe(c),
				"Rendez le serveur accessible depuis Internet puis demandez un nouveau certificat.", "cert.obtain:"+a.PublicHost)
		case "mismatch":
			b.add("TLS_MISMATCH", Error, "Certificats SSL", "Mauvais certificat pour "+a.PublicHost, "Le certificat ne couvre pas ce nom de domaine.", certs.Describe(c),
				"Demandez un certificat pour ce nom (Let's Encrypt) ou importez le bon certificat.", "cert.obtain:"+a.PublicHost)
		case "untrusted":
			b.add("TLS_UNTRUSTED", Error, "Certificats SSL", "Certificat non reconnu pour "+a.PublicHost, "Certificat auto-signé, de test (staging) ou chaîne incomplète.", certs.Describe(c),
				"Désactivez le mode « staging » de Let's Encrypt dans les paramètres et demandez un certificat.", "cert.obtain:"+a.PublicHost)
		case "missing":
			b.add("TLS_MISSING", Error, "Certificats SSL", "Aucun certificat HTTPS pour "+a.PublicHost, "Let's Encrypt ne peut délivrer le certificat que si le nom pointe vers ce serveur et si le port 80 ou 443 est joignable depuis Internet.",
				certs.Describe(c), "Corrigez d'abord DNS et accès extérieur, puis cliquez « Obtenir le certificat ».", "cert.obtain:"+a.PublicHost)
		}
	}
	if e := f.External; e != nil {
		switch e.Status {
		case "reachable":
			b.add("EXT_APP_OK", Info, "Accès depuis Internet", a.Name+" accessible depuis Internet", "", e.Detail+" "+nodesTxt(e), "", "")
		case "unreachable":
			b.add("EXT_APP_DOWN", Critical, "Accès depuis Internet", a.Name+" injoignable depuis Internet", "Voir l'arbre de diagnostic pour le point de blocage.", e.Detail+" "+nodesTxt(e),
				blockingAdvice(s, a.PublicHost), "")
		}
	}
}

func svcTxt(name, st string) string {
	if name == "" || st == "" {
		return ""
	}
	return fmt.Sprintf(" — service %s : %s", name, st)
}

func nodesTxt(e *external.Result) string {
	var parts []string
	for _, n := range e.Nodes {
		st := "échec"
		if n.OK {
			st = "OK"
		}
		parts = append(parts, fmt.Sprintf("[%s : %s, %s]", n.Node, st, n.Detail))
	}
	return strings.Join(parts, " ")
}

func blockingAdvice(s *Snapshot, key string) string {
	if nodes, ok := s.Trees[key]; ok {
		if n := Blocking(nodes); n != nil {
			return "Point de blocage : " + n.Name + " — " + n.Detail + " " + n.Advice
		}
	}
	return "Consultez l'arbre de diagnostic."
}

// notOurs reports whether something answered but was not the MARWA proxy (token mismatch).
func notOurs(r *external.Result) bool {
	if r == nil || r.Target.ExpectToken == "" || r.TokenMatch {
		return false
	}
	for _, n := range r.Nodes {
		if n.HTTPStatus > 0 && n.HTTPStatus != 200 {
			return true
		}
	}
	return false
}

func analyzeExternal(s *Snapshot, b *builder) {
	if !s.ExternalRan {
		return
	}
	const comp = "Accès depuis Internet"
	for _, x := range []struct {
		port int
		res  *external.Result
	}{{80, s.Ext80}, {443, s.Ext443}} {
		if x.res == nil {
			continue
		}
		switch x.res.Status {
		case "reachable":
			b.add(fmt.Sprintf("EXT_%d_OK", x.port), Info, comp, fmt.Sprintf("Port %d accessible depuis Internet", x.port), "", x.res.Detail+" "+nodesTxt(x.res), "", "")
		case "unreachable":
			sev := Critical
			if x.port == 80 && s.Ext443 != nil && s.Ext443.Status == "reachable" {
				sev = Warning // HTTPS works; only the HTTP redirect / HTTP-01 challenge is affected
			}
			b.add(fmt.Sprintf("EXT_%d_DOWN", x.port), sev, comp, fmt.Sprintf("Port %d inaccessible depuis Internet", x.port), "Les tests extérieurs n'atteignent pas le serveur.",
				x.res.Detail+" "+nodesTxt(x.res), blockingAdvice(s, GlobalTree), "")
		default:
			b.add(fmt.Sprintf("EXT_%d_UNVERIFIED", x.port), Warning, comp, fmt.Sprintf("Accès au port %d non vérifié", x.port), "Aucun point de contrôle extérieur n'a pu effectuer le test.", x.res.Detail,
				"Activez check-host.net ou configurez une sonde MARWA sur un VPS (Paramètres). Un test depuis le réseau local ne prouve pas l'accessibilité publique.", "")
		}
		if notOurs(x.res) {
			b.add("EXT_NOT_OURS", Error, comp, fmt.Sprintf("Un autre équipement répond sur le port %d", x.port), "Le port public répond mais ce n'est pas MARWA SERVER MANAGER (interface du routeur, autre serveur).",
				nodesTxt(x.res), "Vérifiez que la redirection de ports pointe vers "+s.LocalIP()+" et désactivez l'administration distante du routeur sur ce port.", "")
		}
	}
	if s.ISP != nil && s.ISP.Done && len(s.ISP.BlockedPort) > 0 {
		b.add("EXT_ISP_BLOCK", Critical, "Opérateur", "Ports bloqués par l'opérateur", "Le serveur est joignable sur un port de test mais pas sur les ports standard : l'opérateur filtre ces ports entrants.",
			s.ISP.Detail, "Demandez à l'opérateur de lever le filtrage (souvent une option de la box), ou utilisez un VPS relais / tunnel inverse.", "")
	}
}
