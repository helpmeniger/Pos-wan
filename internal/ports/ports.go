// Package ports inspects listening ports, identifies the owning processes/services,
// detects conflicts and probes local services.
package ports

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

// Listener is a listening TCP socket.
type Listener struct {
	Address string `json:"address"`
	Port    int    `json:"port"`
	PID     int    `json:"pid"`
	Process string `json:"process"`
	Path    string `json:"path"`
	Service string `json:"service"`
}

// Exposed reports whether the socket listens on all interfaces (not only loopback).
func (l Listener) Exposed() bool {
	return l.Address == "0.0.0.0" || l.Address == "::" || (l.Address != "127.0.0.1" && l.Address != "::1")
}

const script = `
$svc=@{}; Get-CimInstance Win32_Service -Filter 'ProcessId>0' | ForEach-Object { $svc[[int]$_.ProcessId]=$_.Name }
$procs=@{}; Get-Process | ForEach-Object { $procs[$_.Id]=@{n=$_.ProcessName;p=[string]$_.Path} }
$l=@(Get-NetTCPConnection -State Listen -ErrorAction SilentlyContinue | ForEach-Object {
 $p=$procs[[int]$_.OwningProcess]
 @{a=$_.LocalAddress;port=[int]$_.LocalPort;pid=[int]$_.OwningProcess;n=[string]$p.n;path=[string]$p.p;s=[string]$svc[[int]$_.OwningProcess]} })
ConvertTo-Json -InputObject @($l) -Compress
`

// Scanner lists listeners.
type Scanner struct{ R sysexec.Runner }

// Listeners returns all TCP listeners.
func (s *Scanner) Listeners(ctx context.Context) ([]Listener, error) {
	out, err := s.R.PowerShell(ctx, script)
	if errors.Is(err, sysexec.ErrUnsupported) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return Parse(out)
}

// Parse decodes the PowerShell output.
func Parse(out []byte) ([]Listener, error) {
	var raw []struct {
		A    string `json:"a"`
		Port int    `json:"port"`
		PID  int    `json:"pid"`
		N    string `json:"n"`
		Path string `json:"path"`
		S    string `json:"s"`
	}
	str := strings.TrimPrefix(strings.TrimSpace(string(out)), "\ufeff")
	if str == "" || str == "null" {
		return nil, nil
	}
	if err := json.Unmarshal([]byte(str), &raw); err != nil {
		return nil, fmt.Errorf("lecture des ports en écoute: %w", err)
	}
	var ls []Listener
	seen := map[string]bool{}
	for _, r := range raw {
		k := fmt.Sprintf("%s|%d", r.A, r.Port)
		if seen[k] {
			continue
		}
		seen[k] = true
		ls = append(ls, Listener{Address: r.A, Port: r.Port, PID: r.PID, Process: r.N, Path: r.Path, Service: r.S})
	}
	sort.Slice(ls, func(i, j int) bool { return ls[i].Port < ls[j].Port })
	return ls, nil
}

// Owners returns listeners on a port.
func Owners(ls []Listener, port int) []Listener {
	var out []Listener
	for _, l := range ls {
		if l.Port == port {
			out = append(out, l)
		}
	}
	return out
}

// Describe returns "process (service, PID n)".
func Describe(l Listener) string {
	s := l.Process
	if s == "" {
		s = "processus inconnu"
	}
	if l.Service != "" {
		s += " (service " + l.Service + ", PID " + fmt.Sprint(l.PID) + ")"
	} else {
		s += fmt.Sprintf(" (PID %d)", l.PID)
	}
	return s
}

// IsFree reports whether a TCP port can be bound on all interfaces.
func IsFree(port int) bool {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return false
	}
	l.Close()
	return true
}

// TCPOpen reports whether host:port accepts connections.
func TCPOpen(ctx context.Context, host string, port int, timeout time.Duration) (bool, time.Duration, error) {
	d := net.Dialer{Timeout: timeout}
	s := time.Now()
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, fmt.Sprint(port)))
	if err != nil {
		return false, 0, err
	}
	c.Close()
	return true, time.Since(s), nil
}

// HTTPProbe is the result of an HTTP request against a local service.
type HTTPProbe struct {
	URL        string  `json:"url"`
	StatusCode int     `json:"status_code"`
	Server     string  `json:"server"`
	LatencyMs  float64 `json:"latency_ms"`
	Location   string  `json:"location"`
	Error      string  `json:"error"`
	Snippet    string  `json:"-"`
}

// OK reports a 2xx/3xx answer (401 counts as alive: authentication required).
func (p *HTTPProbe) OK() bool {
	return p.Error == "" && p.StatusCode > 0 && (p.StatusCode < 400 || p.StatusCode == 401)
}

// ProbeHTTP performs a GET without following redirects. host overrides the Host header when non-empty.
func ProbeHTTP(ctx context.Context, url, host string, timeout time.Duration) *HTTPProbe {
	p := &HTTPProbe{URL: url}
	cl := &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport:     &http.Transport{Proxy: nil, TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: host}}, // local probe only
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		p.Error = err.Error()
		return p
	}
	if host != "" {
		req.Host = host
	}
	req.Header.Set("User-Agent", "MarwaServerManager-HealthCheck")
	s := time.Now()
	resp, err := cl.Do(req)
	if err != nil {
		p.Error = err.Error()
		return p
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	p.StatusCode, p.Server, p.Location = resp.StatusCode, resp.Header.Get("Server"), resp.Header.Get("Location")
	p.LatencyMs = float64(time.Since(s).Microseconds()) / 1000
	p.Snippet = string(b)
	return p
}

// HTTPStatusMeaning explains common HTTP error codes in French.
func HTTPStatusMeaning(code int) (title, cause, solution string) {
	switch code {
	case 403:
		return "Erreur HTTP 403 (accès interdit)", "Le serveur web refuse l'accès : droits du dossier, directive « Require local » (WampServer) ou liste d'adresses autorisées.",
			"Autorisez l'accès dans la configuration du serveur web (ex. WampServer : « Require all granted » pour le dossier) et vérifiez les permissions NTFS du dossier."
	case 404:
		return "Erreur HTTP 404 (page introuvable)", "L'adresse locale déclarée ne correspond à aucun dossier/route de l'application.",
			"Vérifiez l'adresse locale de l'application (ex. http://127.0.0.1/pos-marwa/public) et le dossier racine du serveur web."
	case 500:
		return "Erreur HTTP 500 (erreur interne)", "L'application a rencontré une erreur (configuration PHP, fichier .env, base de données, permissions sur storage/).",
			"Consultez les journaux de l'application (ex. storage/logs/laravel.log) et du serveur web ; vérifiez la connexion à la base de données."
	case 502:
		return "Erreur HTTP 502 (passerelle incorrecte)", "Le serveur intermédiaire n'a pas obtenu de réponse valide de l'application (PHP-CGI/FastCGI ou application arrêtée).",
			"Redémarrez l'application ou PHP-FPM/FastCGI et vérifiez le port amont configuré."
	case 503:
		return "Erreur HTTP 503 (service indisponible)", "L'application est en maintenance, surchargée ou arrêtée.",
			"Vérifiez le mode maintenance (ex. « php artisan up » pour Laravel) et l'état des services."
	}
	if code >= 500 {
		return fmt.Sprintf("Erreur HTTP %d", code), "Erreur côté serveur.", "Consultez les journaux de l'application."
	}
	return fmt.Sprintf("Réponse HTTP %d", code), "Réponse inattendue.", "Vérifiez l'adresse locale de l'application."
}
