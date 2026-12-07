// Package publicip detects the public IPv4/IPv6 addresses seen from the Internet,
// using several independent services and a majority vote.
package publicip

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/helpmeniger/pos-wan/internal/ipx"
)

// Result is the outcome of public IP detection.
type Result struct {
	IPv4        string            `json:"ipv4"`
	IPv4Class   ipx.Class         `json:"ipv4_class"`
	IPv4Agree   int               `json:"ipv4_agree"`
	IPv4Sources int               `json:"ipv4_sources"`
	IPv6        string            `json:"ipv6"`
	IPv6Agree   int               `json:"ipv6_agree"`
	Answers     map[string]string `json:"answers"`
	Errors      []string          `json:"errors"`
	DetectedAt  time.Time         `json:"detected_at"`
}

// Detector queries public IP echo services.
type Detector struct {
	V4      []string
	V6      []string
	Timeout time.Duration
	// Client factory per address family (tcp4 / tcp6).
	Client func(network string) *http.Client
}

// New returns a detector with default services.
func New() *Detector {
	return &Detector{
		V4:      []string{"https://api.ipify.org", "https://ipv4.icanhazip.com", "https://checkip.amazonaws.com", "https://v4.ident.me"},
		V6:      []string{"https://api6.ipify.org", "https://ipv6.icanhazip.com", "https://v6.ident.me"},
		Timeout: 8 * time.Second,
		Client:  familyClient,
	}
}

func familyClient(network string) *http.Client {
	d := &net.Dialer{Timeout: 5 * time.Second}
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			return d.DialContext(ctx, network, addr)
		},
		TLSHandshakeTimeout: 5 * time.Second,
	}
	return &http.Client{Transport: tr, Timeout: 8 * time.Second}
}

// Detect queries all services concurrently.
func (d *Detector) Detect(ctx context.Context) *Result {
	r := &Result{Answers: map[string]string{}, DetectedAt: time.Now()}
	var mu sync.Mutex
	var wg sync.WaitGroup
	query := func(family string, url string) {
		defer wg.Done()
		ip, err := d.fetch(ctx, family, url)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			r.Errors = append(r.Errors, fmt.Sprintf("%s: %v", url, err))
			return
		}
		r.Answers[url] = ip
	}
	for _, u := range d.V4 {
		wg.Add(1)
		go query("tcp4", u)
	}
	for _, u := range d.V6 {
		wg.Add(1)
		go query("tcp6", u)
	}
	wg.Wait()
	var v4, v6 []string
	for u, ip := range r.Answers {
		if contains(d.V4, u) && ipx.Is4(ip) {
			v4 = append(v4, ip)
		}
		if contains(d.V6, u) && ipx.Is6(ip) {
			v6 = append(v6, ip)
		}
	}
	r.IPv4, r.IPv4Agree = majority(v4)
	r.IPv4Sources = len(v4)
	r.IPv6, r.IPv6Agree = majority(v6)
	if r.IPv4 != "" {
		r.IPv4Class = ipx.Classify(r.IPv4)
	}
	sort.Strings(r.Errors)
	return r
}

func (d *Detector) fetch(ctx context.Context, family, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, d.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "MarwaServerManager")
	resp, err := d.Client(family).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("statut HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 256))
	if err != nil {
		return "", err
	}
	ip := strings.TrimSpace(string(b))
	if net.ParseIP(ip) == nil {
		return "", fmt.Errorf("réponse invalide %q", ip)
	}
	return ip, nil
}

func majority(ips []string) (string, int) {
	count := map[string]int{}
	best, n := "", 0
	for _, ip := range ips {
		count[ip]++
	}
	for ip, c := range count {
		if c > n || (c == n && ip < best) {
			best, n = ip, c
		}
	}
	return best, n
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
