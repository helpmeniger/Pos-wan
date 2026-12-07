// Package nat handles the router: discovery (UPnP IGD, NAT-PMP, PCP), port mappings,
// WAN address retrieval and NAT / double NAT / CGNAT classification.
package nat

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/huin/goupnp"
	"github.com/huin/goupnp/dcps/internetgateway2"
	natpmp "github.com/jackpal/go-nat-pmp"

	"github.com/helpmeniger/pos-wan/internal/ipx"
	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

// Mapping is a port forwarding entry.
type Mapping struct {
	ExternalPort int    `json:"external_port"`
	InternalPort int    `json:"internal_port"`
	InternalIP   string `json:"internal_ip"`
	Protocol     string `json:"protocol"`
	Description  string `json:"description"`
	Enabled      bool   `json:"enabled"`
	LeaseSeconds int    `json:"lease_seconds"`
	Method       string `json:"method"`
}

// UPnPInfo describes the UPnP Internet Gateway Device.
type UPnPInfo struct {
	Available       bool      `json:"available"`
	FriendlyName    string    `json:"friendly_name"`
	Manufacturer    string    `json:"manufacturer"`
	Model           string    `json:"model"`
	PresentationURL string    `json:"presentation_url"`
	ServiceType     string    `json:"service_type"`
	ExternalIP      string    `json:"external_ip"`
	Mappings        []Mapping `json:"mappings"`
	Error           string    `json:"error,omitempty"`
}

// ProtoInfo is the availability of NAT-PMP or PCP.
type ProtoInfo struct {
	Available  bool   `json:"available"`
	ExternalIP string `json:"external_ip"`
	Error      string `json:"error,omitempty"`
}

// RouterInfo is the result of router discovery.
type RouterInfo struct {
	Gateway        string    `json:"gateway"`
	LocalIP        string    `json:"local_ip"`
	UPnP           UPnPInfo  `json:"upnp"`
	NATPMP         ProtoInfo `json:"natpmp"`
	PCP            ProtoInfo `json:"pcp"`
	AdminURL       string    `json:"admin_url"`
	AdminReachable bool      `json:"admin_reachable"`
	WANIP          string    `json:"wan_ip"`
	WANSource      string    `json:"wan_source"`
	AutoConfig     bool      `json:"auto_config"`
	DiscoveredAt   time.Time `json:"discovered_at"`
}

// igd is the subset of WANIPConnection/WANPPPConnection clients we use.
type igd interface {
	GetExternalIPAddressCtx(ctx context.Context) (string, error)
	AddPortMappingCtx(ctx context.Context, remoteHost string, extPort uint16, proto string, intPort uint16, intClient string, enabled bool, desc string, lease uint32) error
	DeletePortMappingCtx(ctx context.Context, remoteHost string, extPort uint16, proto string) error
	GetGenericPortMappingEntryCtx(ctx context.Context, index uint16) (string, uint16, string, uint16, string, bool, string, uint32, error)
	GetSpecificPortMappingEntryCtx(ctx context.Context, remoteHost string, extPort uint16, proto string) (uint16, string, bool, string, uint32, error)
}

// Router manages port mappings on the gateway.
type Router struct {
	mu       sync.Mutex
	client   igd
	sc       *goupnp.ServiceClient
	gateway  string
	localIP  string
	pmp      bool
	pcp      bool
	R        sysexec.Runner
	HTTP     *http.Client
	Discover func(ctx context.Context) (igd, *goupnp.ServiceClient, error)
}

// NewRouter returns a router manager.
func NewRouter(r sysexec.Runner) *Router {
	return &Router{R: r, HTTP: &http.Client{Timeout: 3 * time.Second}, Discover: discoverIGD}
}

func discoverIGD(ctx context.Context) (igd, *goupnp.ServiceClient, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	var errs []string
	if cs, _, err := internetgateway2.NewWANIPConnection2ClientsCtx(ctx); err == nil && len(cs) > 0 {
		return cs[0], &cs[0].ServiceClient, nil
	} else if err != nil {
		errs = append(errs, err.Error())
	}
	if cs, _, err := internetgateway2.NewWANIPConnection1ClientsCtx(ctx); err == nil && len(cs) > 0 {
		return cs[0], &cs[0].ServiceClient, nil
	} else if err != nil {
		errs = append(errs, err.Error())
	}
	if cs, _, err := internetgateway2.NewWANPPPConnection1ClientsCtx(ctx); err == nil && len(cs) > 0 {
		return cs[0], &cs[0].ServiceClient, nil
	} else if err != nil {
		errs = append(errs, err.Error())
	}
	if len(errs) > 0 {
		return nil, nil, errors.New(strings.Join(errs, "; "))
	}
	return nil, nil, errors.New("aucun routeur UPnP (IGD) n'a répondu")
}

// DiscoverAll probes UPnP, NAT-PMP, PCP and the admin interface of the gateway.
func (r *Router) DiscoverAll(ctx context.Context, gateway, localIP string) *RouterInfo {
	info := &RouterInfo{Gateway: gateway, LocalIP: localIP, DiscoveredAt: time.Now()}
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		c, sc, err := r.Discover(ctx)
		if err != nil {
			info.UPnP.Error = err.Error()
			return
		}
		r.mu.Lock()
		r.client, r.sc = c, sc
		r.mu.Unlock()
		info.UPnP.Available = true
		if sc != nil && sc.RootDevice != nil {
			d := sc.RootDevice.Device
			info.UPnP.FriendlyName, info.UPnP.Manufacturer, info.UPnP.Model = d.FriendlyName, d.Manufacturer, d.ModelName
			info.UPnP.PresentationURL = d.PresentationURL.Str
			if sc.Service != nil {
				info.UPnP.ServiceType = sc.Service.ServiceType
			}
		}
		if ip, err := c.GetExternalIPAddressCtx(ctx); err == nil {
			info.UPnP.ExternalIP = ip
		} else {
			info.UPnP.Error = "adresse WAN: " + err.Error()
		}
		info.UPnP.Mappings = r.listUPnP(ctx, c)
	}()
	go func() {
		defer wg.Done()
		if !ipx.Is4(gateway) {
			info.NATPMP.Error = "passerelle IPv4 inconnue"
			return
		}
		cl := natpmp.NewClientWithTimeout(net.ParseIP(gateway), 2*time.Second)
		res, err := cl.GetExternalAddress()
		if err != nil {
			info.NATPMP.Error = err.Error()
			return
		}
		info.NATPMP.Available = true
		info.NATPMP.ExternalIP = net.IP(res.ExternalIPAddress[:]).String()
	}()
	go func() {
		defer wg.Done()
		if !ipx.Is4(gateway) || localIP == "" {
			info.PCP.Error = "passerelle IPv4 inconnue"
			return
		}
		c := &PCPClient{Gateway: gateway, ClientIP: localIP, Timeout: 2 * time.Second}
		if err := c.Announce(ctx); err != nil {
			info.PCP.Error = err.Error()
			return
		}
		info.PCP.Available = true
	}()
	wg.Wait()
	r.mu.Lock()
	r.gateway, r.localIP, r.pmp, r.pcp = gateway, localIP, info.NATPMP.Available, info.PCP.Available
	r.mu.Unlock()
	switch {
	case info.UPnP.ExternalIP != "":
		info.WANIP, info.WANSource = info.UPnP.ExternalIP, "UPnP"
	case info.NATPMP.ExternalIP != "":
		info.WANIP, info.WANSource = info.NATPMP.ExternalIP, "NAT-PMP"
	case info.PCP.ExternalIP != "":
		info.WANIP, info.WANSource = info.PCP.ExternalIP, "PCP"
	}
	info.AutoConfig = info.UPnP.Available || info.NATPMP.Available || info.PCP.Available
	info.AdminURL, info.AdminReachable = r.adminURL(ctx, gateway, info.UPnP.PresentationURL)
	return info
}

func (r *Router) adminURL(ctx context.Context, gw, presentation string) (string, bool) {
	if strings.HasPrefix(presentation, "http") {
		return presentation, r.reachable(ctx, presentation)
	}
	if gw == "" {
		return "", false
	}
	for _, u := range []string{"http://" + gw + "/", "https://" + gw + "/"} {
		if r.reachable(ctx, u) {
			return u, true
		}
	}
	return "http://" + gw + "/", false
}

func (r *Router) reachable(ctx context.Context, u string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return false
	}
	resp, err := r.HTTP.Do(req)
	if err != nil {
		// A TLS error still means the admin page answers.
		return strings.Contains(err.Error(), "certificate") || strings.Contains(err.Error(), "x509")
	}
	resp.Body.Close()
	return true
}

func (r *Router) listUPnP(ctx context.Context, c igd) []Mapping {
	var out []Mapping
	for i := uint16(0); i < 128; i++ {
		_, ext, proto, intPort, client, en, desc, lease, err := c.GetGenericPortMappingEntryCtx(ctx, i)
		if err != nil {
			break
		}
		out = append(out, Mapping{ExternalPort: int(ext), InternalPort: int(intPort), InternalIP: client, Protocol: proto,
			Description: desc, Enabled: en, LeaseSeconds: int(lease), Method: "UPnP"})
	}
	return out
}

// ErrNoAutoConfig is returned when no automatic configuration protocol is available.
var ErrNoAutoConfig = errors.New("le routeur ne prend en charge ni UPnP, ni NAT-PMP, ni PCP (ou ces fonctions sont désactivées)")

// AddMapping creates a TCP port mapping using the first available protocol.
// It returns the method used and the external port actually assigned.
func (r *Router) AddMapping(ctx context.Context, ext, internal int, internalIP, desc string, leaseSeconds int) (string, int, error) {
	r.mu.Lock()
	c, pmp, pcp, gw, lip := r.client, r.pmp, r.pcp, r.gateway, r.localIP
	r.mu.Unlock()
	if internalIP == "" {
		internalIP = lip
	}
	if ext < 1 || ext > 65535 || internal < 1 || internal > 65535 {
		return "", 0, errors.New("port invalide")
	}
	var errs []string
	if c != nil {
		// Conflict check: refuse to overwrite a mapping that points to another machine.
		if _, client, _, d, _, err := c.GetSpecificPortMappingEntryCtx(ctx, "", uint16(ext), "TCP"); err == nil && client != "" && client != internalIP {
			return "", 0, fmt.Errorf("le port externe %d est déjà redirigé vers %s (%s) ; aucune modification effectuée", ext, client, d)
		}
		err := c.AddPortMappingCtx(ctx, "", uint16(ext), "TCP", uint16(internal), internalIP, true, desc, uint32(leaseSeconds))
		if err != nil && leaseSeconds == 0 {
			err = c.AddPortMappingCtx(ctx, "", uint16(ext), "TCP", uint16(internal), internalIP, true, desc, 604800)
		}
		if err == nil {
			return "UPnP", ext, nil
		}
		errs = append(errs, "UPnP: "+err.Error())
	}
	lease := leaseSeconds
	if lease == 0 {
		lease = 7200
	}
	if pcp && gw != "" {
		res, err := (&PCPClient{Gateway: gw, ClientIP: internalIP}).Map(ctx, internal, ext, uint32(lease))
		if err == nil {
			return "PCP", int(res.ExternalPort), nil
		}
		errs = append(errs, "PCP: "+err.Error())
	}
	if pmp && gw != "" {
		res, err := natpmp.NewClientWithTimeout(net.ParseIP(gw), 3*time.Second).AddPortMapping("tcp", internal, ext, lease)
		if err == nil {
			return "NAT-PMP", int(res.MappedExternalPort), nil
		}
		errs = append(errs, "NAT-PMP: "+err.Error())
	}
	if len(errs) == 0 {
		return "", 0, ErrNoAutoConfig
	}
	return "", 0, errors.New(strings.Join(errs, " ; "))
}

// DeleteMapping removes a TCP port mapping.
func (r *Router) DeleteMapping(ctx context.Context, method string, ext, internal int) error {
	r.mu.Lock()
	c, gw, lip := r.client, r.gateway, r.localIP
	r.mu.Unlock()
	switch method {
	case "UPnP":
		if c == nil {
			return errors.New("routeur UPnP non découvert")
		}
		return c.DeletePortMappingCtx(ctx, "", uint16(ext), "TCP")
	case "PCP":
		_, err := (&PCPClient{Gateway: gw, ClientIP: lip}).Map(ctx, internal, 0, 0)
		return err
	case "NAT-PMP":
		_, err := natpmp.NewClientWithTimeout(net.ParseIP(gw), 3*time.Second).AddPortMapping("tcp", internal, 0, 0)
		return err
	}
	return fmt.Errorf("méthode inconnue %q", method)
}

// HasMapping checks whether ext is forwarded to internalIP:internal (UPnP only; other protocols cannot list).
func (r *Router) HasMapping(ctx context.Context, ext, internal int, internalIP string) (bool, error) {
	r.mu.Lock()
	c := r.client
	r.mu.Unlock()
	if c == nil {
		return false, errors.New("vérification impossible sans UPnP")
	}
	ip, client, en, _, _, err := c.GetSpecificPortMappingEntryCtx(ctx, "", uint16(ext), "TCP")
	if err != nil {
		return false, nil
	}
	return en && client == internalIP && int(ip) == internal, nil
}

// ---------- classification ----------

// Type is the NAT situation.
type Type string

const (
	TypeDirect    Type = "direct"     // public IP directly on the host
	TypeNAT       Type = "nat"        // single NAT on the router: port forwarding works
	TypeDoubleNAT Type = "double_nat" // two NAT levels (box + router)
	TypeCGNAT     Type = "cgnat"      // operator shared address
	TypeUnknown   Type = "unknown"
)

// Analysis is the NAT classification.
type Analysis struct {
	Type        Type     `json:"type"`
	Confidence  string   `json:"confidence"`
	LocalIP     string   `json:"local_ip"`
	RouterWAN   string   `json:"router_wan"`
	PublicIP    string   `json:"public_ip"`
	Hops        []string `json:"hops"`
	Explanation string   `json:"explanation"`
}

// Classify determines the NAT situation from local IP, router WAN IP, observed public IP and traceroute hops.
func Classify(localIP, routerWAN, publicIP string, hops []string) Analysis {
	a := Analysis{LocalIP: localIP, RouterWAN: routerWAN, PublicIP: publicIP, Hops: hops, Type: TypeUnknown, Confidence: "low"}
	if publicIP == "" {
		a.Explanation = "L'adresse IP publique n'a pas pu être détectée : connexion Internet absente ou services de détection inaccessibles."
		return a
	}
	if localIP != "" && localIP == publicIP {
		a.Type, a.Confidence = TypeDirect, "high"
		a.Explanation = "L'adresse publique est configurée directement sur cette machine : aucun NAT, pas de redirection de port nécessaire."
		return a
	}
	if routerWAN != "" {
		switch ipx.Classify(routerWAN) {
		case ipx.ClassCGNAT:
			a.Type, a.Confidence = TypeCGNAT, "high"
			a.Explanation = fmt.Sprintf("L'adresse WAN du routeur (%s) appartient à la plage 100.64.0.0/10 réservée au CGNAT : l'opérateur partage l'adresse publique %s entre plusieurs clients. Les redirections de ports sur votre routeur ne peuvent pas rendre le serveur accessible.", routerWAN, publicIP)
		case ipx.ClassPrivate:
			a.Type, a.Confidence = TypeDoubleNAT, "high"
			a.Explanation = fmt.Sprintf("L'adresse WAN du routeur (%s) est une adresse privée : un second équipement NAT (box de l'opérateur ou routeur amont) se trouve entre ce routeur et Internet. Si cet équipement appartient à l'opérateur, il peut aussi s'agir d'un CGNAT.", routerWAN)
		default:
			if routerWAN == publicIP {
				a.Type, a.Confidence = TypeNAT, "high"
				a.Explanation = fmt.Sprintf("Le routeur détient directement l'adresse publique %s : une redirection de port suffit pour publier le serveur.", publicIP)
			} else {
				a.Type, a.Confidence = TypeCGNAT, "medium"
				a.Explanation = fmt.Sprintf("Le routeur annonce %s mais Internet voit %s : un équipement intermédiaire (CGNAT de l'opérateur, proxy ou VPN actif) traduit l'adresse.", routerWAN, publicIP)
			}
		}
		return a
	}
	// No router information: use traceroute hops (hop 0 is normally the local gateway).
	for i, h := range hops {
		if i == 0 {
			continue
		}
		switch ipx.Classify(h) {
		case ipx.ClassCGNAT:
			a.Type, a.Confidence = TypeCGNAT, "medium"
			a.Explanation = fmt.Sprintf("Le saut réseau n°%d (%s) utilise une adresse CGNAT (100.64.0.0/10) : l'opérateur partage probablement l'adresse publique.", i+1, h)
			return a
		case ipx.ClassPrivate:
			if i == 1 {
				a.Type, a.Confidence = TypeDoubleNAT, "medium"
				a.Explanation = fmt.Sprintf("Le deuxième saut (%s) est une adresse privée : présence probable d'un double NAT (ou d'un réseau privé de l'opérateur).", h)
				return a
			}
		case ipx.ClassPublic:
			a.Type, a.Confidence = TypeNAT, "low"
			a.Explanation = "Le routeur n'a pas communiqué son adresse WAN (UPnP/NAT-PMP indisponibles). Le parcours réseau suggère un NAT simple, à confirmer par un test extérieur."
			return a
		}
	}
	a.Explanation = "Situation NAT indéterminée : le routeur ne communique pas son adresse WAN. Seul un test depuis Internet permettra de conclure."
	return a
}

var ipRe = regexp.MustCompile(`\b(\d{1,3}(?:\.\d{1,3}){3})\b`)

// ParseTracert extracts the hop addresses from "tracert -d" output.
func ParseTracert(out string) []string {
	var hops []string
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || t[0] < '0' || t[0] > '9' {
			continue
		}
		m := ipRe.FindAllString(t, -1)
		if len(m) == 0 {
			hops = append(hops, "*")
			continue
		}
		hops = append(hops, m[len(m)-1])
	}
	return hops
}

// Trace runs a short traceroute towards a public address.
func Trace(ctx context.Context, r sysexec.Runner) ([]string, error) {
	out, err := r.Run(ctx, "tracert", "-d", "-h", "5", "-w", "700", "8.8.8.8")
	if err != nil && len(out) == 0 {
		return nil, err
	}
	return ParseTracert(string(out)), nil
}

// ManualInstructions returns French step-by-step instructions for manual port forwarding.
func ManualInstructions(info *RouterInfo, localIP string, mappings []Mapping) []string {
	admin := "l'adresse de votre routeur (souvent http://192.168.1.1/ ou http://192.168.0.1/)"
	if info != nil && info.AdminURL != "" {
		admin = info.AdminURL
	} else if info != nil && info.Gateway != "" {
		admin = "http://" + info.Gateway + "/"
	}
	steps := []string{
		"Ouvrez l'interface d'administration du routeur : " + admin + " (identifiants souvent indiqués sous la box).",
		"Recherchez la rubrique « Redirection de ports », « NAT/PAT », « Port forwarding » ou « Serveurs virtuels ».",
	}
	for _, m := range mappings {
		steps = append(steps, fmt.Sprintf("Créez la règle : protocole TCP, port externe %d → adresse interne %s, port interne %d (%s).", m.ExternalPort, localIP, m.InternalPort, m.Description))
	}
	steps = append(steps,
		"Réservez l'adresse "+localIP+" pour ce serveur dans le serveur DHCP du routeur (bail statique), afin que la redirection reste valable.",
		"Enregistrez puis revenez dans MARWA SERVER MANAGER et cliquez sur « TESTER L'ACCÈS DEPUIS INTERNET ».",
	)
	return steps
}
