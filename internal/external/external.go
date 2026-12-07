// Package external verifies reachability FROM THE INTERNET using independent vantage points:
//   - a self-hosted MARWA probe (same executable, "probe-server" mode, on a VPS), and/or
//   - the public check-host.net service (several nodes in different countries).
//
// A test from the local network is never considered sufficient.
package external

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Target is what must be reached from the Internet.
type Target struct {
	Kind        string `json:"kind"` // tcp, http, https
	Host        string `json:"host"` // public IP or domain
	Port        int    `json:"port"`
	Path        string `json:"path"`
	ExpectToken string `json:"expect_token,omitempty"`
}

// URL returns the URL for http/https targets.
func (t Target) URL() string {
	p := t.Path
	if p == "" {
		p = "/"
	}
	host := t.Host
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	def := (t.Kind == "http" && t.Port == 80) || (t.Kind == "https" && t.Port == 443) || t.Port == 0
	if !def {
		host += ":" + strconv.Itoa(t.Port)
	}
	return t.Kind + "://" + host + p
}

// Node is the result of one vantage point.
type Node struct {
	Node       string  `json:"node"`
	OK         bool    `json:"ok"`
	LatencyMs  float64 `json:"latency_ms"`
	HTTPStatus int     `json:"http_status,omitempty"`
	Detail     string  `json:"detail"`
}

// Result is the external verdict.
type Result struct {
	Provider   string    `json:"provider"`
	Target     Target    `json:"target"`
	Status     string    `json:"status"` // reachable, unreachable, unverified
	Nodes      []Node    `json:"nodes"`
	TokenMatch bool      `json:"token_match"`
	Detail     string    `json:"detail"`
	CheckedAt  time.Time `json:"checked_at"`
}

// Checker is an external vantage point.
type Checker interface {
	Name() string
	Check(ctx context.Context, t Target) (*Result, error)
}

// Combine runs all checkers and merges the verdicts. It never reports "reachable" without a confirmation.
func Combine(ctx context.Context, checkers []Checker, t Target) *Result {
	out := &Result{Provider: "combiné", Target: t, Status: "unverified", CheckedAt: time.Now()}
	if len(checkers) == 0 {
		out.Detail = "Aucun point de contrôle extérieur configuré : l'accessibilité depuis Internet ne peut pas être confirmée."
		return out
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var results []*Result
	var errs []string
	for _, c := range checkers {
		wg.Add(1)
		go func(c Checker) {
			defer wg.Done()
			r, err := c.Check(ctx, t)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, c.Name()+": "+err.Error())
				return
			}
			results = append(results, r)
		}(c)
	}
	wg.Wait()
	unreach := 0
	var names []string
	for _, r := range results {
		out.Nodes = append(out.Nodes, r.Nodes...)
		out.TokenMatch = out.TokenMatch || r.TokenMatch
		names = append(names, r.Provider)
		switch r.Status {
		case "reachable":
			out.Status = "reachable"
		case "unreachable":
			unreach++
		}
	}
	out.Provider = strings.Join(names, " + ")
	if out.Status != "reachable" && unreach > 0 {
		out.Status = "unreachable"
	}
	switch out.Status {
	case "reachable":
		out.Detail = fmt.Sprintf("Confirmé depuis Internet (%s).", out.Provider)
	case "unreachable":
		out.Detail = fmt.Sprintf("Injoignable depuis Internet selon %s.", out.Provider)
	default:
		out.Detail = "Vérification extérieure impossible : " + strings.Join(errs, " ; ")
	}
	return out
}

// ---------- check-host.net ----------

// CheckHost uses the public check-host.net API.
type CheckHost struct {
	BaseURL  string
	HTTP     *http.Client
	MaxNodes int
	Poll     time.Duration
	Wait     time.Duration
}

// NewCheckHost returns a check-host.net client.
func NewCheckHost() *CheckHost {
	return &CheckHost{BaseURL: "https://check-host.net", HTTP: &http.Client{Timeout: 15 * time.Second}, MaxNodes: 3,
		Poll: 2 * time.Second, Wait: 25 * time.Second}
}

// Name implements Checker.
func (c *CheckHost) Name() string { return "check-host.net" }

func (c *CheckHost) get(ctx context.Context, u string, v any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "MarwaServerManager/1.0")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("statut %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(v)
}

// Check implements Checker.
func (c *CheckHost) Check(ctx context.Context, t Target) (*Result, error) {
	kind, host := "tcp", net.JoinHostPort(t.Host, strconv.Itoa(t.Port))
	if t.Kind == "http" || t.Kind == "https" {
		kind, host = "http", t.URL()
	}
	var start struct {
		OK        int    `json:"ok"`
		RequestID string `json:"request_id"`
		Error     string `json:"error"`
	}
	q := url.Values{"host": {host}, "max_nodes": {strconv.Itoa(c.MaxNodes)}}
	if err := c.get(ctx, c.BaseURL+"/check-"+kind+"?"+q.Encode(), &start); err != nil {
		return nil, err
	}
	if start.OK != 1 || start.RequestID == "" {
		return nil, fmt.Errorf("demande refusée %s", start.Error)
	}
	deadline := time.Now().Add(c.Wait)
	var raw map[string]json.RawMessage
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(c.Poll):
		}
		raw = nil
		if err := c.get(ctx, c.BaseURL+"/check-result/"+start.RequestID, &raw); err != nil {
			return nil, err
		}
		pending := 0
		for _, v := range raw {
			if string(v) == "null" {
				pending++
			}
		}
		if (pending == 0 && len(raw) > 0) || time.Now().After(deadline) {
			break
		}
	}
	r := &Result{Provider: c.Name(), Target: t, CheckedAt: time.Now()}
	for node, v := range raw {
		n := Node{Node: strings.TrimSuffix(node, ".node.check-host.net")}
		if string(v) == "null" {
			n.Detail = "pas de réponse du nœud"
			r.Nodes = append(r.Nodes, n)
			continue
		}
		if kind == "tcp" {
			var arr []map[string]any
			if json.Unmarshal(v, &arr) == nil && len(arr) > 0 {
				if e, ok := arr[0]["error"]; ok {
					n.Detail = fmt.Sprint(e)
				} else if tm, ok := arr[0]["time"].(float64); ok {
					n.OK, n.LatencyMs, n.Detail = true, tm*1000, "connexion TCP établie"
				}
			}
		} else {
			var arr [][]any
			if json.Unmarshal(v, &arr) == nil && len(arr) > 0 && len(arr[0]) >= 3 {
				ok, _ := arr[0][0].(float64)
				tm, _ := arr[0][1].(float64)
				n.LatencyMs, n.Detail = tm*1000, fmt.Sprint(arr[0][2])
				if len(arr[0]) >= 4 && arr[0][3] != nil {
					n.HTTPStatus, _ = strconv.Atoi(fmt.Sprint(arr[0][3]))
				}
				n.OK = ok == 1 || n.HTTPStatus > 0
				if t.ExpectToken != "" && n.HTTPStatus != 200 {
					n.OK = false
				}
			}
		}
		r.Nodes = append(r.Nodes, n)
	}
	r.Status = "unverified"
	okCount, answered := 0, 0
	for _, n := range r.Nodes {
		if n.OK {
			okCount++
		}
		if n.Detail != "pas de réponse du nœud" {
			answered++
		}
	}
	if okCount > 0 {
		r.Status = "reachable"
	} else if answered > 0 {
		r.Status = "unreachable"
	}
	return r, nil
}

// ---------- self-hosted probe ----------

// ProbeClient calls a MARWA probe server deployed outside the local network.
type ProbeClient struct {
	URL   string
	Token string
	HTTP  *http.Client
}

// Name implements Checker.
func (p *ProbeClient) Name() string { return "sonde MARWA (" + hostOf(p.URL) + ")" }

func hostOf(u string) string {
	if x, err := url.Parse(u); err == nil {
		return x.Host
	}
	return u
}

// Check implements Checker.
func (p *ProbeClient) Check(ctx context.Context, t Target) (*Result, error) {
	b, _ := json.Marshal(t)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(p.URL, "/")+"/v1/check", strings.NewReader(string(b)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+p.Token)
	req.Header.Set("Content-Type", "application/json")
	cl := p.HTTP
	if cl == nil {
		cl = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("sonde : statut %d", resp.StatusCode)
	}
	var pr ProbeResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&pr); err != nil {
		return nil, err
	}
	r := &Result{Provider: p.Name(), Target: t, CheckedAt: time.Now(), TokenMatch: pr.TokenMatch}
	n := Node{Node: hostOf(p.URL), OK: pr.Reachable, LatencyMs: pr.LatencyMs, HTTPStatus: pr.HTTPStatus, Detail: pr.Detail}
	if t.ExpectToken != "" && !pr.TokenMatch {
		n.OK = false
		if pr.Reachable {
			n.Detail += " (le port répond, mais ce n'est pas MARWA SERVER MANAGER : un autre équipement répond)"
		}
	}
	r.Nodes = []Node{n}
	r.Status = "unreachable"
	if n.OK {
		r.Status = "reachable"
	}
	return r, nil
}

// ProbeResponse is returned by the probe server.
type ProbeResponse struct {
	Reachable  bool    `json:"reachable"`
	LatencyMs  float64 `json:"latency_ms"`
	HTTPStatus int     `json:"http_status"`
	TokenMatch bool    `json:"token_match"`
	TLSIssuer  string  `json:"tls_issuer,omitempty"`
	TLSError   string  `json:"tls_error,omitempty"`
	Detail     string  `json:"detail"`
}

// ProbeHandler implements the probe server API (deploy it on a VPS with "probe-server").
func ProbeHandler(token string) http.Handler {
	var mu sync.Mutex
	hits := map[string][]time.Time{}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/check", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == "" || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			time.Sleep(500 * time.Millisecond)
			http.Error(w, "non autorisé", http.StatusUnauthorized)
			return
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		mu.Lock()
		now := time.Now()
		var recent []time.Time
		for _, t := range hits[ip] {
			if now.Sub(t) < time.Minute {
				recent = append(recent, t)
			}
		}
		if len(recent) >= 30 {
			mu.Unlock()
			http.Error(w, "trop de requêtes", http.StatusTooManyRequests)
			return
		}
		hits[ip] = append(recent, now)
		mu.Unlock()
		var t Target
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&t); err != nil || t.Host == "" || t.Port < 1 || t.Port > 65535 {
			http.Error(w, "requête invalide", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(RunProbe(r.Context(), t))
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok") })
	return mux
}

// RunProbe performs the check from the probe's vantage point.
func RunProbe(ctx context.Context, t Target) *ProbeResponse {
	pr := &ProbeResponse{}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	start := time.Now()
	if t.Kind == "tcp" || t.Kind == "" {
		c, err := (&net.Dialer{Timeout: 8 * time.Second}).DialContext(ctx, "tcp", net.JoinHostPort(t.Host, strconv.Itoa(t.Port)))
		if err != nil {
			pr.Detail = "connexion TCP impossible : " + err.Error()
			return pr
		}
		c.Close()
		pr.Reachable, pr.LatencyMs, pr.Detail = true, ms(start), "connexion TCP établie"
		return pr
	}
	tr := &http.Transport{Proxy: nil, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // validity reported separately
		DialContext: (&net.Dialer{Timeout: 8 * time.Second}).DialContext}
	cl := &http.Client{Transport: tr, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL(), nil)
	if err != nil {
		pr.Detail = err.Error()
		return pr
	}
	req.Header.Set("User-Agent", "MarwaProbe/1.0")
	resp, err := cl.Do(req)
	if err != nil {
		pr.Detail = "requête impossible : " + err.Error()
		return pr
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	pr.Reachable, pr.LatencyMs, pr.HTTPStatus = true, ms(start), resp.StatusCode
	pr.Detail = "réponse HTTP " + strconv.Itoa(resp.StatusCode)
	if t.ExpectToken != "" {
		pr.TokenMatch = strings.Contains(string(body), t.ExpectToken)
	}
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		leaf := resp.TLS.PeerCertificates[0]
		pr.TLSIssuer = leaf.Issuer.CommonName
		host := t.Host
		if err := leaf.VerifyHostname(host); err != nil {
			pr.TLSError = err.Error()
		}
	}
	return pr
}

func ms(s time.Time) float64 { return float64(time.Since(s).Microseconds()) / 1000 }

// ErrNoChecker is returned when no external checker is enabled.
var ErrNoChecker = errors.New("aucun point de contrôle extérieur")
