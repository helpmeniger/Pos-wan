// Package proxy is the built-in HTTPS reverse proxy of MARWA SERVER MANAGER.
// It routes public host names (pos.mondomaine.com, ...) to local applications,
// obtains and renews Let's Encrypt certificates automatically (ACME HTTP-01 and TLS-ALPN-01),
// redirects HTTP to HTTPS, and protects applications (rate limiting, bans, blocked paths,
// security headers, kill switch).
package proxy

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

// Route maps a public host to a local application.
type Route struct {
	AppID        int64
	Name         string
	Host         string
	Upstream     *url.URL // scheme://host:port
	BasePath     string   // path prefix of the application on the upstream ("/pos-marwa/public")
	PreserveHost bool
	RewriteBody  bool
	Enabled      bool
	Blocked      []string
}

// NewRoute builds a route from an application definition.
func NewRoute(id int64, name, host, localURL string, enabled, preserveHost, rewriteBody bool, blocked string) (*Route, error) {
	u, err := url.Parse(localURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("adresse locale invalide %q", localURL)
	}
	r := &Route{AppID: id, Name: name, Host: strings.ToLower(host), Upstream: &url.URL{Scheme: u.Scheme, Host: u.Host},
		BasePath: strings.TrimRight(u.Path, "/"), PreserveHost: preserveHost, RewriteBody: rewriteBody, Enabled: enabled}
	for _, l := range strings.Split(blocked, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			r.Blocked = append(r.Blocked, l)
		}
	}
	return r, nil
}

// Config configures the proxy.
type Config struct {
	HTTPAddr   string // e.g. ":80" or ":8880"
	HTTPSAddr  string // e.g. ":443" or ":8443"
	CacheDir   string // ACME cache (certificates/acme)
	CustomDir  string // manually imported certificates (certificates/custom/<host>/{fullchain,privkey}.pem)
	Email      string
	Staging    bool
	HSTS       bool
	ProbeToken string
}

// SecuritySink receives security events.
type SecuritySink interface {
	SecurityEvent(remote, host, kind, detail string)
}

// Status describes the running state.
type Status struct {
	Running     bool      `json:"running"`
	HTTPAddr    string    `json:"http_addr"`
	HTTPSAddr   string    `json:"https_addr"`
	HTTPError   string    `json:"http_error,omitempty"`
	HTTPSError  string    `json:"https_error,omitempty"`
	Routes      int       `json:"routes"`
	Suspended   bool      `json:"suspended"`
	StartedAt   time.Time `json:"started_at"`
	Requests    int64     `json:"requests"`
	Blocked     int64     `json:"blocked"`
	Upstream5xx int64     `json:"upstream_5xx"`
}

// Server is the reverse proxy.
type Server struct {
	cfg       Config
	routes    atomic.Pointer[map[string]*Route]
	suspended atomic.Bool
	Guard     *Guard
	Sink      SecuritySink
	acme      *autocert.Manager
	customMu  sync.RWMutex
	custom    map[string]*tls.Certificate
	access    io.Writer
	accessMu  sync.Mutex
	mu        sync.Mutex
	httpSrv   *http.Server
	httpsSrv  *http.Server
	status    Status
	reqs      atomic.Int64
	blocked   atomic.Int64
	up5xx     atomic.Int64
	transport http.RoundTripper
}

// New creates a proxy server.
func New(cfg Config, access io.Writer) *Server {
	s := &Server{cfg: cfg, Guard: NewGuard(), custom: map[string]*tls.Certificate{}, access: access}
	empty := map[string]*Route{}
	s.routes.Store(&empty)
	s.transport = &http.Transport{
		Proxy:                 nil,
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:          200,
		IdleConnTimeout:       90 * time.Second,
		ResponseHeaderTimeout: 120 * time.Second,
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: true}, // upstream is local (loopback/LAN)
	}
	s.acme = &autocert.Manager{
		Prompt:      autocert.AcceptTOS,
		Cache:       autocert.DirCache(cfg.CacheDir),
		Email:       cfg.Email,
		RenewBefore: 30 * 24 * time.Hour,
		HostPolicy: func(_ context.Context, host string) error {
			if r := s.route(host); r != nil && r.Enabled {
				return nil
			}
			return fmt.Errorf("hôte non publié: %s", host)
		},
	}
	if cfg.Staging {
		s.acme.Client = &acme.Client{DirectoryURL: "https://acme-staging-v02.api.letsencrypt.org/directory"}
	}
	s.LoadCustomCerts()
	return s
}

// SetRoutes atomically replaces the routing table.
func (s *Server) SetRoutes(rs []*Route) {
	m := make(map[string]*Route, len(rs))
	for _, r := range rs {
		if r.Host != "" {
			m[r.Host] = r
		}
	}
	s.routes.Store(&m)
}

// Routes returns the routing table.
func (s *Server) Routes() map[string]*Route { return *s.routes.Load() }

func (s *Server) route(host string) *Route {
	h := strings.ToLower(host)
	if hh, _, err := net.SplitHostPort(h); err == nil {
		h = hh
	}
	return (*s.routes.Load())[strings.TrimSuffix(h, ".")]
}

// Suspend activates or deactivates the global kill switch (all publications return 503).
func (s *Server) Suspend(v bool) { s.suspended.Store(v) }

// Suspended reports the kill switch state.
func (s *Server) Suspended() bool { return s.suspended.Load() }

// LoadCustomCerts loads manually imported certificates.
func (s *Server) LoadCustomCerts() {
	if s.cfg.CustomDir == "" {
		return
	}
	m := map[string]*tls.Certificate{}
	dirs, _ := os.ReadDir(s.cfg.CustomDir)
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		base := filepath.Join(s.cfg.CustomDir, d.Name())
		c, err := tls.LoadX509KeyPair(filepath.Join(base, "fullchain.pem"), filepath.Join(base, "privkey.pem"))
		if err == nil {
			m[strings.ToLower(d.Name())] = &c
		}
	}
	s.customMu.Lock()
	s.custom = m
	s.customMu.Unlock()
}

// TLSConfig returns the TLS configuration (TLS 1.2 minimum).
func (s *Server) TLSConfig() *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		NextProtos: []string{"h2", "http/1.1", acme.ALPNProto},
		GetCertificate: func(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
			name := strings.ToLower(h.ServerName)
			s.customMu.RLock()
			c := s.custom[name]
			s.customMu.RUnlock()
			if c != nil {
				return c, nil
			}
			if name == "" {
				return nil, errors.New("SNI absent : accès par adresse IP refusé")
			}
			return s.acme.GetCertificate(h)
		},
	}
}

// ObtainCertificate asks Let's Encrypt for a certificate now (requires the host to be reachable from Internet).
func (s *Server) ObtainCertificate(ctx context.Context, host string) (*tls.Certificate, error) {
	hello := &tls.ClientHelloInfo{
		ServerName:        host,
		SignatureSchemes:  []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256},
		SupportedCurves:   []tls.CurveID{tls.CurveP256},
		CipherSuites:      []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256},
		SupportedVersions: []uint16{tls.VersionTLS13, tls.VersionTLS12},
	}
	type res struct {
		c   *tls.Certificate
		err error
	}
	ch := make(chan res, 1)
	go func() { c, err := s.acme.GetCertificate(hello); ch <- res{c, err} }()
	select {
	case r := <-ch:
		return r.c, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Start binds the HTTP and HTTPS listeners. Errors (e.g. port in use) are reported in Status.
func (s *Server) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status.Running {
		return nil
	}
	s.status = Status{HTTPAddr: s.cfg.HTTPAddr, HTTPSAddr: s.cfg.HTTPSAddr, StartedAt: time.Now()}
	var errs []string
	if s.cfg.HTTPAddr != "" {
		ln, err := net.Listen("tcp", s.cfg.HTTPAddr)
		if err != nil {
			s.status.HTTPError = err.Error()
			errs = append(errs, "HTTP "+s.cfg.HTTPAddr+": "+err.Error())
		} else {
			s.httpSrv = &http.Server{Handler: s.acme.HTTPHandler(http.HandlerFunc(s.serveHTTP)), ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 120 * time.Second}
			go s.httpSrv.Serve(ln)
		}
	}
	if s.cfg.HTTPSAddr != "" {
		ln, err := net.Listen("tcp", s.cfg.HTTPSAddr)
		if err != nil {
			s.status.HTTPSError = err.Error()
			errs = append(errs, "HTTPS "+s.cfg.HTTPSAddr+": "+err.Error())
		} else {
			s.httpsSrv = &http.Server{Handler: http.HandlerFunc(s.serveHTTPS), TLSConfig: s.TLSConfig(),
				ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 120 * time.Second, ErrorLog: nil}
			go s.httpsSrv.Serve(tls.NewListener(ln, s.httpsSrv.TLSConfig))
		}
	}
	s.status.Running = s.httpSrv != nil || s.httpsSrv != nil
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, " ; "))
	}
	return nil
}

// Stop shuts the listeners down.
func (s *Server) Stop(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.httpSrv != nil {
		s.httpSrv.Shutdown(ctx)
		s.httpSrv = nil
	}
	if s.httpsSrv != nil {
		s.httpsSrv.Shutdown(ctx)
		s.httpsSrv = nil
	}
	s.status.Running = false
}

// Status returns the state of the proxy.
func (s *Server) Status() Status {
	s.mu.Lock()
	st := s.status
	s.mu.Unlock()
	st.Routes = len(s.Routes())
	st.Suspended = s.Suspended()
	st.Requests, st.Blocked, st.Upstream5xx = s.reqs.Load(), s.blocked.Load(), s.up5xx.Load()
	return st
}

func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func (s *Server) event(ip, host, kind, detail string) {
	if s.Sink != nil {
		s.Sink.SecurityEvent(ip, host, kind, detail)
	}
}

// probe answers the reachability probe used by external tests.
func (s *Server) probe(w http.ResponseWriter, r *http.Request) bool {
	const prefix = "/.well-known/marwa-probe/"
	if !strings.HasPrefix(r.URL.Path, prefix) || s.cfg.ProbeToken == "" {
		return false
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if strings.TrimPrefix(r.URL.Path, prefix) == s.cfg.ProbeToken {
		io.WriteString(w, "MARWA-OK "+s.cfg.ProbeToken)
	} else {
		w.WriteHeader(http.StatusNotFound)
	}
	return true
}

// ProbeToken returns the token answered on /.well-known/marwa-probe/<token>.
func (s *Server) ProbeToken() string { return s.cfg.ProbeToken }

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	s.reqs.Add(1)
	if s.probe(w, r) {
		return
	}
	rt := s.route(r.Host)
	if rt == nil {
		page(w, http.StatusNotFound, "Site inconnu", "Aucune application n'est publiée sous ce nom.")
		return
	}
	target := "https://" + rt.Host + portSuffix(s.cfg.HTTPSAddr, true) + r.URL.RequestURI()
	code := http.StatusMovedPermanently
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		code = http.StatusPermanentRedirect
	}
	http.Redirect(w, r, target, code)
}

// portSuffix returns "" for standard external ports. Internal ports may differ when the router translates them,
// therefore redirects always target the standard port 443.
func portSuffix(string, bool) string { return "" }

type statusWriter struct {
	http.ResponseWriter
	code int
	n    int64
}

func (w *statusWriter) WriteHeader(c int) { w.code = c; w.ResponseWriter.WriteHeader(c) }
func (w *statusWriter) Write(b []byte) (int, error) {
	if w.code == 0 {
		w.code = 200
	}
	n, err := w.ResponseWriter.Write(b)
	w.n += int64(n)
	return n, err
}
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

type ctxKey struct{}

func (s *Server) serveHTTPS(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.reqs.Add(1)
	ip := clientIP(r)
	sw := &statusWriter{ResponseWriter: w}
	defer func() { s.logAccess(r, ip, sw.code, sw.n, time.Since(start)) }()
	if s.probe(sw, r) {
		return
	}
	rt := s.route(r.Host)
	if rt == nil {
		page(sw, http.StatusNotFound, "Site inconnu", "Aucune application n'est publiée sous ce nom.")
		return
	}
	if s.Guard.Banned(ip) {
		s.blocked.Add(1)
		page(sw, http.StatusForbidden, "Accès bloqué", "Trop de tentatives suspectes depuis votre adresse. Réessayez plus tard.")
		return
	}
	if !s.Guard.Allow(ip) {
		s.blocked.Add(1)
		sw.Header().Set("Retry-After", "10")
		page(sw, http.StatusTooManyRequests, "Trop de requêtes", "Veuillez patienter quelques secondes.")
		return
	}
	if s.Suspended() || !rt.Enabled {
		page(sw, http.StatusServiceUnavailable, "Service suspendu", "La publication de cette application est temporairement désactivée par l'administrateur.")
		return
	}
	if PathBlocked(r.URL.Path, rt.Blocked) {
		s.blocked.Add(1)
		s.event(ip, rt.Host, "chemin_bloque", r.Method+" "+r.URL.Path)
		if s.Guard.RecordFailure(ip) {
			s.event(ip, rt.Host, "ip_bannie", "trop d'accès à des chemins sensibles")
		}
		page(sw, http.StatusNotFound, "Introuvable", "La ressource demandée n'existe pas.")
		return
	}
	if r.Method == http.MethodPost && IsLoginPath(r.URL.Path) {
		if s.Guard.RecordLogin(ip) {
			s.event(ip, rt.Host, "ip_bannie", "tentatives de connexion répétées sur "+r.URL.Path)
		}
	}
	if s.cfg.HSTS {
		sw.Header().Set("Strict-Transport-Security", "max-age=31536000")
	}
	rp := &httputil.ReverseProxy{
		Rewrite:        func(pr *httputil.ProxyRequest) { rewrite(pr, rt) },
		Transport:      s.transport,
		FlushInterval:  -1,
		ModifyResponse: func(resp *http.Response) error { return s.modify(resp, rt, ip) },
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			s.up5xx.Add(1)
			s.event(ip, rt.Host, "application_injoignable", err.Error())
			page(w, http.StatusBadGateway, "Application indisponible", "L'application ne répond pas pour le moment. L'administrateur a été averti.")
		},
	}
	rp.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), ctxKey{}, rt)))
}

// UpstreamPath computes the upstream path for an incoming path, avoiding a duplicated base path.
func UpstreamPath(base, in string) string {
	if in == "" {
		in = "/"
	}
	if base == "" || in == base || strings.HasPrefix(in, base+"/") {
		return in
	}
	return base + in
}

func rewrite(pr *httputil.ProxyRequest, rt *Route) {
	out := pr.Out
	out.URL.Scheme = rt.Upstream.Scheme
	out.URL.Host = rt.Upstream.Host
	out.URL.Path = UpstreamPath(rt.BasePath, pr.In.URL.Path)
	out.URL.RawPath = ""
	out.URL.RawQuery = pr.In.URL.RawQuery
	pr.SetXForwarded()
	if rt.PreserveHost {
		out.Host = pr.In.Host
	} else {
		out.Host = rt.Upstream.Host
	}
	out.Header.Set("X-Forwarded-Port", "443")
	if rt.RewriteBody {
		out.Header.Set("Accept-Encoding", "identity")
	}
}

// origins returns the upstream origins that must be rewritten to the public HTTPS origin.
func origins(rt *Route) []string {
	h := rt.Upstream.Hostname()
	port := rt.Upstream.Port()
	var hosts []string
	for _, n := range []string{h, "localhost", "127.0.0.1"} {
		if port != "" {
			hosts = append(hosts, n+":"+port)
		}
		if port == "" || port == "80" {
			hosts = append(hosts, n)
		}
	}
	var out []string
	for _, x := range hosts {
		out = append(out, "http://"+x)
	}
	out = append(out, "http://"+rt.Host)
	return out
}

func publicOrigin(rt *Route) string { return "https://" + rt.Host }

func (s *Server) modify(resp *http.Response, rt *Route, ip string) error {
	h := resp.Header
	// Redirects pointing to the local origin are rewritten to the public HTTPS origin.
	if loc := h.Get("Location"); loc != "" {
		for _, o := range origins(rt) {
			if loc == o || strings.HasPrefix(loc, o+"/") || strings.HasPrefix(loc, o+"?") {
				h.Set("Location", publicOrigin(rt)+strings.TrimPrefix(loc, o))
				break
			}
		}
	}
	// Cookies are marked Secure since they are only served over HTTPS.
	if cs := h.Values("Set-Cookie"); len(cs) > 0 {
		h.Del("Set-Cookie")
		for _, c := range cs {
			if !strings.Contains(strings.ToLower(c), "secure") {
				c += "; Secure"
			}
			h.Add("Set-Cookie", c)
		}
	}
	h.Del("X-Powered-By")
	h.Del("Server")
	setIfAbsent(h, "X-Content-Type-Options", "nosniff")
	setIfAbsent(h, "X-Frame-Options", "SAMEORIGIN")
	setIfAbsent(h, "Referrer-Policy", "strict-origin-when-cross-origin")
	if h.Get("Content-Security-Policy") == "" {
		h.Set("Content-Security-Policy", "upgrade-insecure-requests")
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		if s.Guard.RecordFailure(ip) {
			s.event(ip, rt.Host, "ip_bannie", fmt.Sprintf("trop de réponses %d", resp.StatusCode))
		}
	}
	if resp.StatusCode >= 500 {
		s.up5xx.Add(1)
	}
	if !rt.RewriteBody || h.Get("Content-Encoding") != "" {
		return nil
	}
	ct := strings.ToLower(h.Get("Content-Type"))
	if !(strings.Contains(ct, "text/html") || strings.Contains(ct, "text/css") || strings.Contains(ct, "javascript") || strings.Contains(ct, "application/json")) {
		return nil
	}
	if resp.ContentLength > 8<<20 {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20+1))
	resp.Body.Close()
	if err != nil {
		return err
	}
	if len(body) <= 8<<20 {
		body = RewriteOrigins(body, origins(rt), publicOrigin(rt))
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	h.Set("Content-Length", strconv.Itoa(len(body)))
	return nil
}

// RewriteOrigins replaces local origins (also JSON-escaped) by the public origin.
func RewriteOrigins(body []byte, from []string, to string) []byte {
	for _, o := range from {
		body = replaceOrigin(body, o, to)
		esc := strings.ReplaceAll(o, "/", `\/`)
		body = replaceOrigin(body, esc, strings.ReplaceAll(to, "/", `\/`))
	}
	return body
}

// replaceOrigin replaces origin occurrences only when followed by a delimiter (avoids "127.0.0.10").
func replaceOrigin(body []byte, from, to string) []byte {
	f := []byte(from)
	if !bytes.Contains(body, f) {
		return body
	}
	var out bytes.Buffer
	for {
		i := bytes.Index(body, f)
		if i < 0 {
			out.Write(body)
			return out.Bytes()
		}
		end := i + len(f)
		if end < len(body) {
			c := body[end]
			if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '.' || c == '-' || c == ':' {
				out.Write(body[:end])
				body = body[end:]
				continue
			}
		}
		out.Write(body[:i])
		out.WriteString(to)
		body = body[end:]
	}
}

func setIfAbsent(h http.Header, k, v string) {
	if h.Get(k) == "" {
		h.Set(k, v)
	}
}

func (s *Server) logAccess(r *http.Request, ip string, code int, n int64, d time.Duration) {
	if s.access == nil {
		return
	}
	line := fmt.Sprintf("%s %s %q %s %q %d %d %dms %q\n", time.Now().Format(time.RFC3339), ip, r.Host, r.Method,
		r.URL.RequestURI(), code, n, d.Milliseconds(), r.UserAgent())
	s.accessMu.Lock()
	s.access.Write([]byte(line))
	s.accessMu.Unlock()
}

func page(w http.ResponseWriter, code int, title, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	fmt.Fprintf(w, `<!doctype html><html lang="fr"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>%s</title>
<style>body{font-family:Segoe UI,Arial,sans-serif;background:#f3f5f8;color:#1d2939;display:flex;align-items:center;justify-content:center;height:100vh;margin:0}
div{background:#fff;padding:32px 40px;border-radius:12px;box-shadow:0 4px 24px #0001;max-width:520px}h1{font-size:22px;margin:0 0 8px}p{color:#475467}small{color:#98a2b3}</style>
</head><body><div><h1>%s</h1><p>%s</p><small>Erreur %d</small></div></body></html>`, html.EscapeString(title), html.EscapeString(title), html.EscapeString(msg), code)
}

// Close stops the servers and closes the access log (required on Windows, where open files cannot be removed).
func (s *Server) Close(ctx context.Context) {
	s.Stop(ctx)
	s.accessMu.Lock()
	defer s.accessMu.Unlock()
	if c, ok := s.access.(io.Closer); ok {
		c.Close()
	}
}

// Close closes the current file; a later Write reopens it.
func (d *DailyAccessLog) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.f == nil {
		return nil
	}
	err := d.f.Close()
	d.f, d.day = nil, ""
	return err
}

// DailyAccessLog returns a writer appending to logs/access-YYYY-MM-DD.log.
type DailyAccessLog struct {
	Dir string
	mu  sync.Mutex
	day string
	f   *os.File
}

// Write implements io.Writer.
func (d *DailyAccessLog) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	day := time.Now().Format("2006-01-02")
	if d.f == nil || d.day != day {
		if d.f != nil {
			d.f.Close()
		}
		f, err := os.OpenFile(filepath.Join(d.Dir, "access-"+day+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
		if err != nil {
			return 0, err
		}
		d.f, d.day = f, day
	}
	return d.f.Write(p)
}

// LocalRequest sends a request through the routing logic in-process (without TLS) and returns the status code.
// It verifies the proxy configuration for a host independently of certificates and network.
func (s *Server) LocalRequest(host, path string) (int, string) {
	req, err := http.NewRequest(http.MethodGet, "https://"+host+path, nil)
	if err != nil {
		return 0, err.Error()
	}
	req.RemoteAddr = "127.0.0.1:0"
	req.Header.Set("User-Agent", "MarwaServerManager-HealthCheck")
	rec := &recorder{h: http.Header{}}
	s.serveHTTPS(rec, req)
	if rec.code == 0 {
		rec.code = 200
	}
	return rec.code, ""
}

type recorder struct {
	h    http.Header
	code int
	n    int
}

func (r *recorder) Header() http.Header { return r.h }
func (r *recorder) Write(b []byte) (int, error) {
	if r.code == 0 {
		r.code = 200
	}
	r.n += len(b)
	return len(b), nil
}
func (r *recorder) WriteHeader(c int) {
	if r.code == 0 {
		r.code = c
	}
}

// HasCertificate reports whether a certificate is already stored for host (ACME cache or imported).
func (s *Server) HasCertificate(host string) bool {
	host = strings.ToLower(host)
	s.customMu.RLock()
	_, ok := s.custom[host]
	s.customMu.RUnlock()
	if ok {
		return true
	}
	for _, k := range []string{host, host + "+rsa"} {
		if _, err := os.Stat(filepath.Join(s.cfg.CacheDir, k)); err == nil {
			return true
		}
	}
	return false
}

// Config returns the configuration.
func (s *Server) Config() Config { return s.cfg }
