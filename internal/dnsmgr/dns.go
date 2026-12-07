// Package dnsmgr verifies DNS records (A/AAAA) against the public IP on several public
// resolvers (propagation) and updates dynamic DNS providers when the IP changes.
package dnsmgr

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
)

// Resolver resolves A/AAAA records through one DNS server.
type Resolver interface {
	Lookup(ctx context.Context, server, host string) (v4, v6 []string, err error)
}

// NetResolver queries a specific DNS server over UDP/TCP 53.
type NetResolver struct{ Timeout time.Duration }

// Lookup implements Resolver.
func (n NetResolver) Lookup(ctx context.Context, server, host string) ([]string, []string, error) {
	t := n.Timeout
	if t == 0 {
		t = 4 * time.Second
	}
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		d := net.Dialer{Timeout: t}
		return d.DialContext(ctx, network, net.JoinHostPort(server, "53"))
	}}
	ctx, cancel := context.WithTimeout(ctx, t)
	defer cancel()
	ips, err := r.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, nil, err
	}
	var v4, v6 []string
	for _, ip := range ips {
		if ip.IP.To4() != nil {
			v4 = append(v4, ip.IP.String())
		} else {
			v6 = append(v6, ip.IP.String())
		}
	}
	sort.Strings(v4)
	sort.Strings(v6)
	return v4, v6, nil
}

// PublicResolvers are queried to measure propagation.
var PublicResolvers = map[string]string{
	"1.1.1.1": "Cloudflare", "8.8.8.8": "Google", "9.9.9.9": "Quad9", "208.67.222.222": "OpenDNS",
}

// ResolverAnswer is the answer of one resolver.
type ResolverAnswer struct {
	Server string   `json:"server"`
	Name   string   `json:"name"`
	V4     []string `json:"v4"`
	V6     []string `json:"v6"`
	Error  string   `json:"error,omitempty"`
	Match  bool     `json:"match"`
}

// Check is the verification of one host name.
type Check struct {
	Host        string           `json:"host"`
	ExpectedV4  string           `json:"expected_v4"`
	ExpectedV6  string           `json:"expected_v6"`
	Answers     []ResolverAnswer `json:"answers"`
	Propagation float64          `json:"propagation"` // % of resolvers returning the expected IPv4
	Status      string           `json:"status"`      // ok, partial, wrong_ip, nxdomain, error, aaaa_mismatch
	Problems    []string         `json:"problems"`
	CheckedAt   time.Time        `json:"checked_at"`
}

// Checker verifies host names.
type Checker struct {
	R       Resolver
	Servers map[string]string
}

// NewChecker returns a checker using public resolvers.
func NewChecker() *Checker { return &Checker{R: NetResolver{}, Servers: PublicResolvers} }

// Verify resolves host on every server and compares with the expected public IPs.
func (c *Checker) Verify(ctx context.Context, host, expectV4, expectV6 string) *Check {
	res := &Check{Host: host, ExpectedV4: expectV4, ExpectedV6: expectV6, CheckedAt: time.Now()}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for srv, name := range c.Servers {
		wg.Add(1)
		go func(srv, name string) {
			defer wg.Done()
			a := ResolverAnswer{Server: srv, Name: name}
			v4, v6, err := c.R.Lookup(ctx, srv, host)
			if err != nil {
				a.Error = err.Error()
			}
			a.V4, a.V6 = v4, v6
			a.Match = expectV4 != "" && contains(v4, expectV4)
			mu.Lock()
			res.Answers = append(res.Answers, a)
			mu.Unlock()
		}(srv, name)
	}
	wg.Wait()
	sort.Slice(res.Answers, func(i, j int) bool { return res.Answers[i].Server < res.Answers[j].Server })
	analyze(res)
	return res
}

func analyze(res *Check) {
	n, match, nx, errs := len(res.Answers), 0, 0, 0
	others := map[string]bool{}
	v6seen := map[string]bool{}
	for _, a := range res.Answers {
		if a.Match {
			match++
		}
		if a.Error != "" {
			if strings.Contains(a.Error, "no such host") {
				nx++
			} else {
				errs++
			}
		}
		for _, ip := range a.V4 {
			if ip != res.ExpectedV4 {
				others[ip] = true
			}
		}
		for _, ip := range a.V6 {
			v6seen[ip] = true
		}
	}
	if n > 0 {
		res.Propagation = float64(int(1000*float64(match)/float64(n))) / 10
	}
	switch {
	case res.ExpectedV4 == "":
		res.Status = "error"
		res.Problems = append(res.Problems, "IP publique inconnue : comparaison impossible.")
	case match == n && n > 0:
		res.Status = "ok"
	case nx == n:
		res.Status = "nxdomain"
		res.Problems = append(res.Problems, fmt.Sprintf("Le nom %s n'existe pas dans le DNS : créez un enregistrement A vers %s.", res.Host, res.ExpectedV4))
	case match == 0 && len(others) > 0:
		res.Status = "wrong_ip"
		res.Problems = append(res.Problems, fmt.Sprintf("L'enregistrement A de %s pointe vers %s au lieu de %s.", res.Host, keys(others), res.ExpectedV4))
	case match > 0:
		res.Status = "partial"
		res.Problems = append(res.Problems, fmt.Sprintf("Propagation DNS incomplète (%.0f %% des résolveurs).", res.Propagation))
	default:
		res.Status = "error"
		res.Problems = append(res.Problems, "Les résolveurs DNS n'ont pas pu répondre.")
	}
	// An AAAA record that does not point to this server breaks IPv6 clients (they try IPv6 first).
	if len(v6seen) > 0 {
		if res.ExpectedV6 == "" {
			res.Problems = append(res.Problems, fmt.Sprintf("Un enregistrement AAAA (%s) existe alors que le serveur n'a pas d'IPv6 publique : les clients IPv6 n'atteindront pas le serveur. Supprimez-le.", keys(v6seen)))
			if res.Status == "ok" {
				res.Status = "aaaa_mismatch"
			}
		} else if !v6seen[res.ExpectedV6] {
			res.Problems = append(res.Problems, fmt.Sprintf("L'enregistrement AAAA pointe vers %s au lieu de %s.", keys(v6seen), res.ExpectedV6))
			if res.Status == "ok" {
				res.Status = "aaaa_mismatch"
			}
		}
	}
}

func keys(m map[string]bool) string {
	var l []string
	for k := range m {
		l = append(l, k)
	}
	sort.Strings(l)
	return strings.Join(l, ", ")
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
