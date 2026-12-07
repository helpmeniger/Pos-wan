package dnsmgr

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DDNSConfig holds the non-secret settings of a dynamic DNS provider.
type DDNSConfig struct {
	// duckdns: Domain = sub-domain (without .duckdns.org)
	// cloudflare: Zone = "mondomaine.com", Record = full name, Proxied=false
	// dyndns2: Server = "dynupdate.no-ip.com", Username = "...", Hostname = full name
	Domain   string `json:"domain,omitempty"`
	Zone     string `json:"zone,omitempty"`
	Record   string `json:"record,omitempty"`
	Server   string `json:"server,omitempty"`
	Username string `json:"username,omitempty"`
	Hostname string `json:"hostname,omitempty"`
}

// Providers lists supported providers.
var Providers = map[string]string{
	"duckdns":    "DuckDNS (gratuit, sous-domaine .duckdns.org)",
	"cloudflare": "Cloudflare DNS (API token, zone DNS:Edit)",
	"dyndns2":    "Protocole DynDNS2 (No-IP, Dynu, DynDNS, OVH DynHost, ...)",
}

// Updater updates DDNS records.
type Updater struct {
	HTTP *http.Client
	// Base URLs, overridable in tests.
	DuckDNSURL    string
	CloudflareAPI string
}

// NewUpdater returns an updater with production endpoints.
func NewUpdater() *Updater {
	return &Updater{HTTP: &http.Client{Timeout: 15 * time.Second}, DuckDNSURL: "https://www.duckdns.org/update",
		CloudflareAPI: "https://api.cloudflare.com/client/v4"}
}

// Update sets the record to ip (IPv4). secret is the token or password.
func (u *Updater) Update(ctx context.Context, provider string, cfg DDNSConfig, secret, ip, host string) (string, error) {
	if secret == "" {
		return "", errors.New("secret (jeton / mot de passe) manquant")
	}
	switch provider {
	case "duckdns":
		return u.duck(ctx, cfg, secret, ip, host)
	case "cloudflare":
		return u.cloudflare(ctx, cfg, secret, ip, host)
	case "dyndns2":
		return u.dyndns2(ctx, cfg, secret, ip, host)
	}
	return "", fmt.Errorf("fournisseur DNS dynamique inconnu %q", provider)
}

func (u *Updater) do(req *http.Request) (int, []byte, error) {
	req.Header.Set("User-Agent", "MarwaServerManager/1.0")
	resp, err := u.HTTP.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, b, nil
}

func (u *Updater) duck(ctx context.Context, cfg DDNSConfig, token, ip, host string) (string, error) {
	d := cfg.Domain
	if d == "" {
		d = strings.TrimSuffix(host, ".duckdns.org")
	}
	q := url.Values{"domains": {d}, "token": {token}, "ip": {ip}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.DuckDNSURL+"?"+q.Encode(), nil)
	code, b, err := u.do(req)
	if err != nil {
		return "", err
	}
	body := strings.TrimSpace(string(b))
	if code != 200 || !strings.HasPrefix(body, "OK") {
		return "", fmt.Errorf("DuckDNS a refusé la mise à jour (%d %s) : vérifiez le jeton et le sous-domaine", code, body)
	}
	return "DuckDNS mis à jour : " + d + ".duckdns.org → " + ip, nil
}

func (u *Updater) cloudflare(ctx context.Context, cfg DDNSConfig, token, ip, host string) (string, error) {
	record := cfg.Record
	if record == "" {
		record = host
	}
	zone := cfg.Zone
	if zone == "" {
		parts := strings.Split(record, ".")
		if len(parts) < 2 {
			return "", errors.New("zone Cloudflare inconnue")
		}
		zone = strings.Join(parts[len(parts)-2:], ".")
	}
	call := func(method, path string, body any) (map[string]any, error) {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequestWithContext(ctx, method, u.CloudflareAPI+path, rd)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		_, b, err := u.do(req)
		if err != nil {
			return nil, err
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, fmt.Errorf("réponse Cloudflare illisible")
		}
		if ok, _ := m["success"].(bool); !ok {
			return nil, fmt.Errorf("Cloudflare: %v", m["errors"])
		}
		return m, nil
	}
	m, err := call(http.MethodGet, "/zones?name="+url.QueryEscape(zone), nil)
	if err != nil {
		return "", err
	}
	zs, _ := m["result"].([]any)
	if len(zs) == 0 {
		return "", fmt.Errorf("zone %s introuvable sur ce compte Cloudflare", zone)
	}
	zid, _ := zs[0].(map[string]any)["id"].(string)
	m, err = call(http.MethodGet, "/zones/"+zid+"/dns_records?type=A&name="+url.QueryEscape(record), nil)
	if err != nil {
		return "", err
	}
	rs, _ := m["result"].([]any)
	payload := map[string]any{"type": "A", "name": record, "content": ip, "ttl": 120, "proxied": false}
	if len(rs) == 0 {
		if _, err := call(http.MethodPost, "/zones/"+zid+"/dns_records", payload); err != nil {
			return "", err
		}
		return "Cloudflare : enregistrement A créé " + record + " → " + ip, nil
	}
	rid, _ := rs[0].(map[string]any)["id"].(string)
	if _, err := call(http.MethodPut, "/zones/"+zid+"/dns_records/"+rid, payload); err != nil {
		return "", err
	}
	return "Cloudflare : enregistrement A mis à jour " + record + " → " + ip, nil
}

func (u *Updater) dyndns2(ctx context.Context, cfg DDNSConfig, password, ip, host string) (string, error) {
	if cfg.Server == "" || cfg.Username == "" {
		return "", errors.New("serveur et identifiant DynDNS2 obligatoires")
	}
	h := cfg.Hostname
	if h == "" {
		h = host
	}
	srv := cfg.Server
	if !strings.HasPrefix(srv, "http") {
		srv = "https://" + srv
	}
	q := url.Values{"hostname": {h}, "myip": {ip}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(srv, "/")+"/nic/update?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(cfg.Username, password)
	code, b, err := u.do(req)
	if err != nil {
		return "", err
	}
	body := strings.TrimSpace(string(b))
	if code == 200 && (strings.HasPrefix(body, "good") || strings.HasPrefix(body, "nochg")) {
		return "DynDNS2 : " + h + " → " + ip + " (" + body + ")", nil
	}
	return "", fmt.Errorf("mise à jour DynDNS2 refusée (%d %s)", code, body)
}
