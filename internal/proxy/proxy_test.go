package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T, upstream string) *Server {
	t.Helper()
	s := New(Config{HTTPAddr: ":0", HTTPSAddr: ":0", CacheDir: t.TempDir(), CustomDir: t.TempDir(), HSTS: true, ProbeToken: "tok123"}, io.Discard)
	rt, err := NewRoute(1, "POS MARWA", "pos.example.com", upstream+"/pos-marwa/public", true, true, true, ".env\n/vendor/\n*.sql")
	if err != nil {
		t.Fatal(err)
	}
	s.SetRoutes([]*Route{rt})
	return s
}

func get(s *Server, method, host, path, ip string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "https://"+host+path, nil)
	r.RemoteAddr = ip + ":5555"
	w := httptest.NewRecorder()
	s.serveHTTPS(w, r)
	return w
}

func TestUpstreamPath(t *testing.T) {
	for _, c := range [][3]string{
		{"/pos-marwa/public", "/", "/pos-marwa/public/"},
		{"/pos-marwa/public", "/login", "/pos-marwa/public/login"},
		{"/pos-marwa/public", "/pos-marwa/public/login", "/pos-marwa/public/login"},
		{"", "/x", "/x"},
	} {
		if got := UpstreamPath(c[0], c[1]); got != c[2] {
			t.Errorf("UpstreamPath(%q,%q)=%q, attendu %q", c[0], c[1], got, c[2])
		}
	}
}

func TestRoutingRewritesPathHostLocationCookies(t *testing.T) {
	var gotPath, gotHost, gotProto string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotHost, gotProto = r.URL.Path, r.Host, r.Header.Get("X-Forwarded-Proto")
		if r.URL.Path == "/pos-marwa/public/old" {
			http.Redirect(w, r, "http://"+r.Context().Value(http.LocalAddrContextKey).(interface{ String() string }).String()+"/pos-marwa/public/login", http.StatusFound)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "laravel_session", Value: "x"})
		w.Header().Set("X-Powered-By", "PHP/8.2")
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, `<a href="`+"http://"+r.Context().Value(http.LocalAddrContextKey).(interface{ String() string }).String()+`/pos-marwa/public/x">x</a>`)
	}))
	defer up.Close()
	s := newTestServer(t, up.URL)
	w := get(s, "GET", "pos.example.com", "/caisse?id=3", "198.51.100.1")
	if w.Code != 200 || gotPath != "/pos-marwa/public/caisse" || gotHost != "pos.example.com" || gotProto != "https" {
		t.Fatalf("code=%d path=%q host=%q proto=%q", w.Code, gotPath, gotHost, gotProto)
	}
	if c := w.Header().Get("Set-Cookie"); !strings.Contains(c, "Secure") {
		t.Errorf("cookie non sécurisé : %q", c)
	}
	if w.Header().Get("X-Powered-By") != "" || w.Header().Get("Strict-Transport-Security") == "" {
		t.Errorf("en-têtes de sécurité incorrects : %v", w.Header())
	}
	if body := w.Body.String(); !strings.Contains(body, "https://pos.example.com/") || strings.Contains(body, "127.0.0.1") {
		t.Errorf("liens locaux non réécrits : %s", body)
	}
	w = get(s, "GET", "pos.example.com", "/old", "198.51.100.1")
	if loc := w.Header().Get("Location"); !strings.HasPrefix(loc, "https://pos.example.com/") {
		t.Errorf("Location non réécrite : %q", loc)
	}
}

func TestBlockedPathsUnknownHostKillSwitchAnd502(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	s := newTestServer(t, up.URL)
	for _, p := range []string{"/.env", "/vendor/autoload.php", "/dump.sql"} {
		if w := get(s, "GET", "pos.example.com", p, "198.51.100.2"); w.Code != 404 {
			t.Errorf("%s doit être bloqué, code %d", p, w.Code)
		}
	}
	if w := get(s, "GET", "inconnu.example.com", "/", "198.51.100.2"); w.Code != 404 {
		t.Errorf("hôte inconnu : %d", w.Code)
	}
	s.Suspend(true)
	if w := get(s, "GET", "pos.example.com", "/", "198.51.100.2"); w.Code != 503 {
		t.Errorf("arrêt d'urgence : %d", w.Code)
	}
	s.Suspend(false)
	up.Close()
	if w := get(s, "GET", "pos.example.com", "/", "198.51.100.2"); w.Code != 502 {
		t.Errorf("application arrêtée : attendu 502, obtenu %d", w.Code)
	}
	if s.Status().Upstream5xx == 0 {
		t.Error("compteur 5xx non incrémenté")
	}
}

func TestProbeAndHTTPRedirect(t *testing.T) {
	s := newTestServer(t, "http://127.0.0.1:1")
	w := get(s, "GET", "anything", "/.well-known/marwa-probe/tok123", "198.51.100.3")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "MARWA-OK tok123") {
		t.Fatalf("sonde : %d %q", w.Code, w.Body.String())
	}
	if w := get(s, "GET", "x", "/.well-known/marwa-probe/mauvais", "198.51.100.3"); w.Code != 404 {
		t.Fatalf("mauvais jeton accepté : %d", w.Code)
	}
	r := httptest.NewRequest("POST", "http://pos.example.com/login?a=1", nil)
	rec := httptest.NewRecorder()
	s.serveHTTP(rec, r)
	if rec.Code != http.StatusPermanentRedirect || rec.Header().Get("Location") != "https://pos.example.com/login?a=1" {
		t.Fatalf("redirection HTTPS : %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestGuardBanAfterBlockedPaths(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	defer up.Close()
	s := newTestServer(t, up.URL)
	s.Guard.FailLimit = 3
	for i := 0; i < 3; i++ {
		get(s, "GET", "pos.example.com", "/.env", "203.0.113.66")
	}
	if w := get(s, "GET", "pos.example.com", "/", "203.0.113.66"); w.Code != 403 {
		t.Fatalf("adresse non bannie : %d", w.Code)
	}
	if w := get(s, "GET", "pos.example.com", "/", "203.0.113.67"); w.Code != 200 {
		t.Fatalf("une autre adresse ne doit pas être bloquée : %d", w.Code)
	}
	s.Guard.Unban("203.0.113.66")
	if w := get(s, "GET", "pos.example.com", "/", "203.0.113.66"); w.Code != 200 {
		t.Fatalf("levée du bannissement : %d", w.Code)
	}
}

func TestGuardRateLimitAndLogin(t *testing.T) {
	g := NewGuard()
	g.RPS, g.Burst, g.LoginLimit = 1, 3, 2
	base := time.Now()
	g.now = func() time.Time { return base }
	allowed := 0
	for i := 0; i < 10; i++ {
		if g.Allow("1.2.3.4") {
			allowed++
		}
	}
	if allowed != 3 {
		t.Fatalf("limite de débit : %d requêtes acceptées, attendu 3", allowed)
	}
	g.RecordLogin("5.6.7.8")
	if !g.RecordLogin("5.6.7.8") || !g.Banned("5.6.7.8") {
		t.Fatal("force brute sur la connexion non bannie")
	}
	if !IsLoginPath("/pos-marwa/public/login") || IsLoginPath("/produits") {
		t.Fatal("IsLoginPath")
	}
}
