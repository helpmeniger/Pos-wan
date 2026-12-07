// Package netinfo diagnoses the local network: adapters, IP addressing, gateway, DNS,
// DHCP/static, duplicate addresses, link quality and Internet connectivity.
package netinfo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"sort"
	"strings"
	"time"

	"github.com/helpmeniger/pos-wan/internal/ipx"
	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

// Adapter is a network interface.
type Adapter struct {
	Index       int      `json:"index"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	MAC         string   `json:"mac"`
	LinkSpeed   string   `json:"link_speed"`
	IPv4        []string `json:"ipv4"`
	PrefixLen   int      `json:"prefix_len"`
	Mask        string   `json:"mask"`
	IPv6        []string `json:"ipv6"`
	Gateway     string   `json:"gateway"`
	GatewayV6   string   `json:"gateway_v6"`
	DNS         []string `json:"dns"`
	DHCP        bool     `json:"dhcp"`
	Duplicate   []string `json:"duplicate"`
	Metric      int      `json:"metric"`
	Profile     string   `json:"profile"`
}

// Info is the local network diagnostic.
type Info struct {
	Adapters []Adapter `json:"adapters"`
	Primary  *Adapter  `json:"primary"`
	Note     string    `json:"note,omitempty"`
}

// LocalIP returns the primary IPv4 address.
func (i *Info) LocalIP() string {
	if i.Primary != nil && len(i.Primary.IPv4) > 0 {
		return i.Primary.IPv4[0]
	}
	return ""
}

const script = `
$cfg=@(Get-NetIPConfiguration -Detailed -ErrorAction SilentlyContinue)
$res=@()
foreach($c in $cfg){
 $a=Get-NetAdapter -InterfaceIndex $c.InterfaceIndex -ErrorAction SilentlyContinue
 $ipif=Get-NetIPInterface -InterfaceIndex $c.InterfaceIndex -AddressFamily IPv4 -ErrorAction SilentlyContinue
 $v4=@(Get-NetIPAddress -InterfaceIndex $c.InterfaceIndex -AddressFamily IPv4 -ErrorAction SilentlyContinue)
 $v6=@(Get-NetIPAddress -InterfaceIndex $c.InterfaceIndex -AddressFamily IPv6 -ErrorAction SilentlyContinue | Where-Object {$_.PrefixOrigin -ne 'WellKnown'})
 $res+=@{index=$c.InterfaceIndex;name=$c.InterfaceAlias;desc=[string]$c.InterfaceDescription;status=[string]$a.Status;mac=[string]$a.MacAddress;
 speed=[string]$a.LinkSpeed;ipv4=@($v4|ForEach-Object{$_.IPAddress});prefix=[int]($v4|Select-Object -First 1).PrefixLength;
 ipv6=@($v6|ForEach-Object{$_.IPAddress});gw=[string]($c.IPv4DefaultGateway|Select-Object -First 1).NextHop;
 gw6=[string]($c.IPv6DefaultGateway|Select-Object -First 1).NextHop;dns=@($c.DNSServer|Where-Object{$_.AddressFamily -eq 2}|ForEach-Object{$_.ServerAddresses}|ForEach-Object{$_});
 dhcp=([string]$ipif.Dhcp -eq 'Enabled');dup=@($v4|Where-Object{[string]$_.AddressState -eq 'Duplicate'}|ForEach-Object{$_.IPAddress});
 metric=[int]$ipif.InterfaceMetric;profile=[string]$c.NetProfile.NetworkCategory}
}
ConvertTo-Json -InputObject @($res) -Depth 4 -Compress
`

type rawAdapter struct {
	Index   int      `json:"index"`
	Name    string   `json:"name"`
	Desc    string   `json:"desc"`
	Status  string   `json:"status"`
	MAC     string   `json:"mac"`
	Speed   string   `json:"speed"`
	IPv4    []string `json:"ipv4"`
	Prefix  int      `json:"prefix"`
	IPv6    []string `json:"ipv6"`
	GW      string   `json:"gw"`
	GW6     string   `json:"gw6"`
	DNS     []string `json:"dns"`
	DHCP    bool     `json:"dhcp"`
	Dup     []string `json:"dup"`
	Metric  int      `json:"metric"`
	Profile string   `json:"profile"`
}

// Collector gathers network information.
type Collector struct{ R sysexec.Runner }

// Collect returns adapters and the primary adapter.
func (c *Collector) Collect(ctx context.Context) (*Info, error) {
	out, err := c.R.PowerShell(ctx, script)
	if errors.Is(err, sysexec.ErrUnsupported) {
		return fallback()
	}
	if err != nil {
		return nil, err
	}
	return Parse(out)
}

// Parse decodes the PowerShell output.
func Parse(out []byte) (*Info, error) {
	var raws []rawAdapter
	s := strings.TrimPrefix(strings.TrimSpace(string(out)), "\ufeff")
	if s == "" || s == "null" {
		s = "[]"
	}
	if err := json.Unmarshal([]byte(s), &raws); err != nil {
		return nil, fmt.Errorf("lecture de la configuration réseau: %w", err)
	}
	info := &Info{}
	for _, r := range raws {
		a := Adapter{Index: r.Index, Name: r.Name, Description: r.Desc, Status: r.Status, MAC: r.MAC, LinkSpeed: r.Speed,
			IPv4: r.IPv4, PrefixLen: r.Prefix, IPv6: r.IPv6, Gateway: r.GW, GatewayV6: r.GW6, DNS: r.DNS, DHCP: r.DHCP,
			Duplicate: r.Dup, Metric: r.Metric, Profile: r.Profile}
		a.Mask = PrefixToMask(a.PrefixLen)
		info.Adapters = append(info.Adapters, a)
	}
	info.Primary = choosePrimary(info.Adapters)
	return info, nil
}

func choosePrimary(ads []Adapter) *Adapter {
	var cands []*Adapter
	for i := range ads {
		a := &ads[i]
		if a.Gateway != "" && len(a.IPv4) > 0 && !strings.EqualFold(a.Status, "Disconnected") {
			cands = append(cands, a)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].Metric < cands[j].Metric })
	return cands[0]
}

// PrefixToMask converts a prefix length to a dotted mask.
func PrefixToMask(p int) string {
	if p <= 0 || p > 32 {
		return ""
	}
	m := net.CIDRMask(p, 32)
	return net.IP(m).String()
}

// SameSubnet reports whether ip and gw are in the same IPv4 subnet.
func SameSubnet(ip, gw string, prefix int) bool {
	a, err1 := netip.ParseAddr(ip)
	b, err2 := netip.ParseAddr(gw)
	if err1 != nil || err2 != nil || prefix <= 0 {
		return false
	}
	p, err := a.Prefix(prefix)
	return err == nil && p.Contains(b)
}

func fallback() (*Info, error) {
	ifs, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	info := &Info{Note: "Plate-forme non Windows : passerelle, DNS et DHCP non détectés."}
	for _, i := range ifs {
		if i.Flags&net.FlagLoopback != 0 {
			continue
		}
		a := Adapter{Index: i.Index, Name: i.Name, MAC: i.HardwareAddr.String(), Status: "Down"}
		if i.Flags&net.FlagUp != 0 {
			a.Status = "Up"
		}
		addrs, _ := i.Addrs()
		for _, ad := range addrs {
			if n, ok := ad.(*net.IPNet); ok {
				if n.IP.To4() != nil {
					a.IPv4 = append(a.IPv4, n.IP.String())
					a.PrefixLen, _ = n.Mask.Size()
				} else if !n.IP.IsLinkLocalUnicast() {
					a.IPv6 = append(a.IPv6, n.IP.String())
				}
			}
		}
		a.Mask = PrefixToMask(a.PrefixLen)
		info.Adapters = append(info.Adapters, a)
	}
	// Outbound route discovery (no packet sent for UDP connect).
	if conn, err := net.Dial("udp4", "8.8.8.8:53"); err == nil {
		local := conn.LocalAddr().(*net.UDPAddr).IP.String()
		conn.Close()
		for k := range info.Adapters {
			for _, ip := range info.Adapters[k].IPv4 {
				if ip == local {
					info.Primary = &info.Adapters[k]
				}
			}
		}
	}
	return info, nil
}

// Connectivity is the result of Internet connectivity tests.
type Connectivity struct {
	Online         bool          `json:"online"`
	DNSWorks       bool          `json:"dns_works"`
	HTTPWorks      bool          `json:"http_works"`
	GatewayReach   bool          `json:"gateway_reachable"`
	GatewayRTTms   float64       `json:"gateway_rtt_ms"`
	LatencyMs      float64       `json:"latency_ms"`
	JitterMs       float64       `json:"jitter_ms"`
	LossPct        float64       `json:"loss_pct"`
	DownloadMbps   float64       `json:"download_mbps"`
	Errors         []string      `json:"errors"`
	TestedAt       time.Time     `json:"tested_at"`
	Duration       time.Duration `json:"duration"`
}

// Tester runs connectivity tests (replaceable in tests).
type Tester struct {
	R          sysexec.Runner
	Dial       func(ctx context.Context, network, addr string) (net.Conn, error)
	HTTP       *http.Client
	Targets    []string // TCP targets used for latency
	ResolveFn  func(ctx context.Context, host string) ([]string, error)
	CheckURL   string
	SpeedURL   string
	SpeedBytes int64
}

// NewTester returns a tester using real network access.
func NewTester(r sysexec.Runner) *Tester {
	d := &net.Dialer{Timeout: 4 * time.Second}
	return &Tester{
		R: r, Dial: d.DialContext, HTTP: &http.Client{Timeout: 10 * time.Second},
		Targets:   []string{"1.1.1.1:443", "8.8.8.8:443", "9.9.9.9:443"},
		ResolveFn: net.DefaultResolver.LookupHost,
		CheckURL:  "http://www.msftconnecttest.com/connecttest.txt",
		SpeedURL:  "https://speed.cloudflare.com/__down?bytes=%d", SpeedBytes: 5_000_000,
	}
}

// Test measures connectivity. gateway may be empty. measureSpeed downloads a small file.
func (t *Tester) Test(ctx context.Context, gateway string, measureSpeed bool) *Connectivity {
	start := time.Now()
	c := &Connectivity{TestedAt: start}
	if gateway != "" {
		if rtt, ok := t.pingGateway(ctx, gateway); ok {
			c.GatewayReach, c.GatewayRTTms = true, rtt
		} else {
			c.Errors = append(c.Errors, "passerelle "+gateway+" injoignable")
		}
	}
	var rtts []float64
	attempts := 0
	for round := 0; round < 3; round++ {
		for _, tg := range t.Targets {
			attempts++
			s := time.Now()
			conn, err := t.Dial(ctx, "tcp", tg)
			if err != nil {
				continue
			}
			rtts = append(rtts, float64(time.Since(s).Microseconds())/1000)
			conn.Close()
		}
	}
	if attempts > 0 {
		c.LossPct = 100 * float64(attempts-len(rtts)) / float64(attempts)
	}
	if len(rtts) > 0 {
		c.Online = true
		var sum float64
		for _, r := range rtts {
			sum += r
		}
		c.LatencyMs = round1(sum / float64(len(rtts)))
		var j float64
		for i := 1; i < len(rtts); i++ {
			d := rtts[i] - rtts[i-1]
			if d < 0 {
				d = -d
			}
			j += d
		}
		if len(rtts) > 1 {
			c.JitterMs = round1(j / float64(len(rtts)-1))
		}
	} else {
		c.Errors = append(c.Errors, "aucune connexion TCP sortante n'a abouti")
	}
	if addrs, err := t.ResolveFn(ctx, "www.microsoft.com"); err == nil && len(addrs) > 0 {
		c.DNSWorks = true
	} else {
		c.Errors = append(c.Errors, fmt.Sprintf("résolution DNS impossible: %v", err))
	}
	if t.CheckURL != "" {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, t.CheckURL, nil)
		if resp, err := t.HTTP.Do(req); err == nil {
			io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
			resp.Body.Close()
			c.HTTPWorks = resp.StatusCode < 500
		} else {
			c.Errors = append(c.Errors, "requête HTTP sortante échouée")
		}
	}
	if measureSpeed && c.Online && t.SpeedURL != "" {
		c.DownloadMbps = t.speed(ctx)
	}
	c.Duration = time.Since(start)
	return c
}

func (t *Tester) pingGateway(ctx context.Context, gw string) (float64, bool) {
	if !ipx.Is4(gw) {
		return 0, false
	}
	out, err := t.R.PowerShell(ctx, "$r=Test-Connection -ComputerName "+sysexec.Quote(gw)+" -Count 2 -ErrorAction SilentlyContinue; if($r){($r|Measure-Object ResponseTime -Average).Average}else{-1}")
	if err == nil {
		var v float64
		if _, e := fmt.Sscan(strings.TrimSpace(strings.ReplaceAll(string(out), ",", ".")), &v); e == nil && v >= 0 {
			return v, true
		}
		return 0, false
	}
	// Fallback without ICMP: a TCP connection attempt (refused = reachable).
	for _, p := range []string{"80", "443", "53"} {
		s := time.Now()
		conn, err := t.Dial(ctx, "tcp", net.JoinHostPort(gw, p))
		if err == nil {
			conn.Close()
			return round1(float64(time.Since(s).Microseconds()) / 1000), true
		}
		if strings.Contains(err.Error(), "refused") {
			return round1(float64(time.Since(s).Microseconds()) / 1000), true
		}
	}
	return 0, false
}

func (t *Tester) speed(ctx context.Context) float64 {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf(t.SpeedURL, t.SpeedBytes), nil)
	s := time.Now()
	resp, err := t.HTTP.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	n, _ := io.Copy(io.Discard, resp.Body)
	d := time.Since(s).Seconds()
	if d <= 0 || n == 0 {
		return 0
	}
	return round1(float64(n) * 8 / d / 1e6)
}

func round1(f float64) float64 { return float64(int64(f*10+0.5)) / 10 }

// StaticConfig describes an IPv4 static configuration.
type StaticConfig struct {
	InterfaceIndex int      `json:"interface_index"`
	IP             string   `json:"ip"`
	PrefixLen      int      `json:"prefix_len"`
	Gateway        string   `json:"gateway"`
	DNS            []string `json:"dns"`
}

// Validate checks a static configuration.
func (s *StaticConfig) Validate() error {
	if s.InterfaceIndex <= 0 {
		return errors.New("interface invalide")
	}
	if ipx.Classify(s.IP) != ipx.ClassPrivate && !ipx.IsPublic(s.IP) {
		return fmt.Errorf("adresse IP invalide: %s", s.IP)
	}
	if s.PrefixLen < 8 || s.PrefixLen > 30 {
		return errors.New("longueur de préfixe invalide")
	}
	if !SameSubnet(s.IP, s.Gateway, s.PrefixLen) {
		return errors.New("la passerelle n'est pas dans le même sous-réseau que l'adresse IP")
	}
	if len(s.DNS) == 0 {
		return errors.New("au moins un serveur DNS est requis")
	}
	for _, d := range s.DNS {
		if !ipx.Is4(d) {
			return fmt.Errorf("serveur DNS invalide: %s", d)
		}
	}
	return nil
}

// ApplyStatic configures a static IPv4 address (the caller must have saved the previous configuration).
func (c *Collector) ApplyStatic(ctx context.Context, s *StaticConfig) error {
	if err := s.Validate(); err != nil {
		return err
	}
	dns := make([]string, len(s.DNS))
	for i, d := range s.DNS {
		dns[i] = sysexec.Quote(d)
	}
	idx := fmt.Sprint(s.InterfaceIndex)
	script := `$i=` + idx + `
Set-NetIPInterface -InterfaceIndex $i -Dhcp Disabled
Get-NetIPAddress -InterfaceIndex $i -AddressFamily IPv4 -ErrorAction SilentlyContinue | Remove-NetIPAddress -Confirm:$false -ErrorAction SilentlyContinue
Get-NetRoute -InterfaceIndex $i -DestinationPrefix '0.0.0.0/0' -ErrorAction SilentlyContinue | Remove-NetRoute -Confirm:$false -ErrorAction SilentlyContinue
New-NetIPAddress -InterfaceIndex $i -IPAddress ` + sysexec.Quote(s.IP) + ` -PrefixLength ` + fmt.Sprint(s.PrefixLen) + ` -DefaultGateway ` + sysexec.Quote(s.Gateway) + ` | Out-Null
Set-DnsClientServerAddress -InterfaceIndex $i -ServerAddresses @(` + strings.Join(dns, ",") + `)`
	_, err := c.R.PowerShell(ctx, script)
	return err
}

// RestoreDHCP returns an interface to DHCP.
func (c *Collector) RestoreDHCP(ctx context.Context, index int) error {
	idx := fmt.Sprint(index)
	_, err := c.R.PowerShell(ctx, `$i=`+idx+`
Get-NetRoute -InterfaceIndex $i -DestinationPrefix '0.0.0.0/0' -ErrorAction SilentlyContinue | Remove-NetRoute -Confirm:$false -ErrorAction SilentlyContinue
Set-NetIPInterface -InterfaceIndex $i -Dhcp Enabled
Set-DnsClientServerAddress -InterfaceIndex $i -ResetServerAddresses
ipconfig /renew | Out-Null`)
	return err
}

// SetDNS sets the DNS servers of an interface.
func (c *Collector) SetDNS(ctx context.Context, index int, servers []string) error {
	q := make([]string, 0, len(servers))
	for _, d := range servers {
		if !ipx.Is4(d) && !ipx.Is6(d) {
			return fmt.Errorf("serveur DNS invalide: %s", d)
		}
		q = append(q, sysexec.Quote(d))
	}
	_, err := c.R.PowerShell(ctx, fmt.Sprintf("Set-DnsClientServerAddress -InterfaceIndex %d -ServerAddresses @(%s)", index, strings.Join(q, ",")))
	return err
}

// ExportConfig returns a textual dump of the network configuration (for backups).
func (c *Collector) ExportConfig(ctx context.Context) ([]byte, error) {
	return c.R.Run(ctx, "netsh", "interface", "ipv4", "dump")
}

// ResetDNS returns DNS servers of an interface to automatic (DHCP).
func (c *Collector) ResetDNS(ctx context.Context, index int) error {
	_, err := c.R.PowerShell(ctx, fmt.Sprintf("Set-DnsClientServerAddress -InterfaceIndex %d -ResetServerAddresses", index))
	return err
}
