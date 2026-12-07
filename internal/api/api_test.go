package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"

	"github.com/helpmeniger/pos-wan/internal/engine"
	"github.com/helpmeniger/pos-wan/internal/logx"
	"github.com/helpmeniger/pos-wan/internal/monitor"
	"github.com/helpmeniger/pos-wan/internal/paths"
	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

type client struct {
	t    *testing.T
	base string
	c    *http.Client
	csrf string
}

func setup(t *testing.T) (*client, *engine.Engine) {
	t.Helper()
	l := paths.New(t.TempDir())
	lg, _ := logx.New(l.Logs, io.Discard)
	e, err := engine.New(engine.Options{Layout: l, Runner: &sysexec.Fake{}, Log: lg, NoListen: true})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(e, monitor.New(e)).Handler())
	t.Cleanup(func() { srv.Close(); e.Close(); lg.Close() })
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: srv.URL, c: &http.Client{Jar: jar}}, e
}

func (c *client) do(method, path string, body any) (int, map[string]any) {
	c.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequestWithContext(context.Background(), method, c.base+path, rd)
	if c.csrf != "" {
		req.Header.Set(csrfHeader, c.csrf)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.c.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	var m map[string]any
	json.NewDecoder(resp.Body).Decode(&m)
	return resp.StatusCode, m
}

const pw = "MotDePasse2026"

func TestAuthFlowCSRFAndConfirm(t *testing.T) {
	c, _ := setup(t)
	if code, m := c.do("GET", "/api/auth/state", nil); code != 200 || m["setup_required"] != true {
		t.Fatalf("état : %d %v", code, m)
	}
	if code, _ := c.do("GET", "/api/dashboard", nil); code != 401 {
		t.Fatalf("accès sans session : %d", code)
	}
	if code, _ := c.do("POST", "/api/auth/setup", map[string]string{"username": "admin", "password": "court"}); code != 400 {
		t.Fatalf("mot de passe faible accepté : %d", code)
	}
	code, m := c.do("POST", "/api/auth/setup", map[string]string{"username": "admin", "password": pw})
	if code != 200 || m["csrf"] == "" {
		t.Fatalf("création : %d %v", code, m)
	}
	if code, _ := c.do("POST", "/api/auth/setup", map[string]string{"username": "pirate", "password": pw + "x"}); code != 409 {
		t.Fatalf("second compte créé sans authentification : %d", code)
	}
	if code, _ := c.do("GET", "/api/dashboard", nil); code != 200 {
		t.Fatalf("tableau de bord : %d", code)
	}
	// modifying request without CSRF token
	if code, _ := c.do("POST", "/api/security/killswitch", map[string]bool{"enabled": true}); code != 403 {
		t.Fatalf("requête sans jeton CSRF acceptée : %d", code)
	}
	c.csrf = m["csrf"].(string)
	if code, _ := c.do("POST", "/api/security/killswitch", map[string]bool{"enabled": true}); code != 200 {
		t.Fatalf("arrêt d'urgence : %d", code)
	}
	// publishing requires explicit confirmation
	code, app := c.do("POST", "/api/apps", map[string]any{"name": "POS MARWA", "local_url": "http://127.0.0.1/pos-marwa/public", "public_host": "pos.example.com", "https": true})
	if code != 200 {
		t.Fatalf("ajout application : %d %v", code, app)
	}
	id := int(app["id"].(float64))
	path := "/api/apps/" + itoa(id) + "/publish"
	if code, _ := c.do("POST", path, map[string]bool{"enabled": true}); code != http.StatusPreconditionRequired {
		t.Fatalf("publication sans confirmation : %d", code)
	}
	if code, _ := c.do("POST", path+"?confirm=yes", map[string]bool{"enabled": true}); code != 200 {
		t.Fatalf("publication confirmée : %d", code)
	}
	if code, _ := c.do("POST", "/api/router/mappings", map[string]int{"external": 80, "internal": 8880}); code != http.StatusPreconditionRequired {
		t.Fatalf("redirection de port sans confirmation : %d", code)
	}
	if code, _ := c.do("POST", "/api/firewall/allow-proxy", nil); code != http.StatusPreconditionRequired {
		t.Fatalf("pare-feu sans confirmation : %d", code)
	}
	if code, _ := c.do("POST", "/api/auth/logout", nil); code != 200 {
		t.Fatalf("déconnexion : %d", code)
	}
	if code, _ := c.do("GET", "/api/dashboard", nil); code != 401 {
		t.Fatalf("session encore valide après déconnexion : %d", code)
	}
}

func TestLoginLockout(t *testing.T) {
	c, _ := setup(t)
	c.do("POST", "/api/auth/setup", map[string]string{"username": "admin", "password": pw})
	c.do("POST", "/api/auth/logout", nil)
	for i := 0; i < maxFailures; i++ {
		if code, _ := c.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "mauvais"}); code != 401 {
			t.Fatalf("échec %d : %d", i, code)
		}
	}
	if code, _ := c.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": pw}); code != 429 {
		t.Fatalf("verrouillage après %d échecs absent : %d", maxFailures, code)
	}
}

func TestForeignHostRejected(t *testing.T) {
	c, _ := setup(t)
	req, _ := http.NewRequest("GET", c.base+"/api/auth/state", nil)
	req.Host = "attaquant.example.com" // DNS rebinding
	resp, err := c.c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == 200 {
		t.Fatal("hôte étranger accepté")
	}
	r2, _ := http.Get(c.base + "/")
	if r2.Header.Get("Content-Security-Policy") == "" || r2.StatusCode != 200 {
		t.Fatalf("console : %d CSP=%q", r2.StatusCode, r2.Header.Get("Content-Security-Policy"))
	}
}

func TestResetAdmin(t *testing.T) {
	c, e := setup(t)
	c.do("POST", "/api/auth/setup", map[string]string{"username": "admin", "password": pw})
	if err := ResetAdmin(e, "admin", "faible"); err == nil {
		t.Fatal("mot de passe faible accepté")
	}
	if err := ResetAdmin(e, "admin", "NouveauMotDePasse9"); err != nil {
		t.Fatal(err)
	}
	c.do("POST", "/api/auth/logout", nil)
	if code, _ := c.do("POST", "/api/auth/login", map[string]string{"username": "admin", "password": "NouveauMotDePasse9"}); code != 200 {
		t.Fatalf("connexion après réinitialisation : %d", code)
	}
}

func itoa(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}
