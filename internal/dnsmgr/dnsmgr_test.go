package dnsmgr

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeResolver map[string][]string // server -> v4

func (f fakeResolver) Lookup(_ context.Context, server, _ string) ([]string, []string, error) {
	v, ok := f[server]
	if !ok {
		return nil, nil, errors.New("lookup pos.example.com: no such host")
	}
	return v, nil, nil
}

func verify(r fakeResolver) *Check {
	c := &Checker{R: r, Servers: map[string]string{"a": "A", "b": "B", "c": "C", "d": "D"}}
	return c.Verify(context.Background(), "pos.example.com", "203.0.113.10", "")
}

func TestDNSStatuses(t *testing.T) {
	ok := []string{"203.0.113.10"}
	old := []string{"198.51.100.7"}
	if c := verify(fakeResolver{"a": ok, "b": ok, "c": ok, "d": ok}); c.Status != "ok" || c.Propagation != 100 {
		t.Fatalf("ok : %+v", c)
	}
	if c := verify(fakeResolver{"a": ok, "b": old, "c": old, "d": ok}); c.Status != "partial" || c.Propagation != 50 {
		t.Fatalf("partial : %+v", c)
	}
	if c := verify(fakeResolver{"a": old, "b": old, "c": old, "d": old}); c.Status != "wrong_ip" || !strings.Contains(c.Problems[0], "198.51.100.7") {
		t.Fatalf("wrong_ip : %+v", c)
	}
	if c := verify(fakeResolver{}); c.Status != "nxdomain" {
		t.Fatalf("nxdomain : %+v", c)
	}
}

func TestDuckDNS(t *testing.T) {
	var q string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q = r.URL.RawQuery
		if r.URL.Query().Get("token") != "bon" {
			io.WriteString(w, "KO")
			return
		}
		io.WriteString(w, "OK")
	}))
	defer srv.Close()
	u := NewUpdater()
	u.DuckDNSURL = srv.URL
	if _, err := u.Update(context.Background(), "duckdns", DDNSConfig{Domain: "monpos"}, "bon", "203.0.113.10", ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(q, "domains=monpos") || !strings.Contains(q, "ip=203.0.113.10") {
		t.Fatalf("requête : %s", q)
	}
	if _, err := u.Update(context.Background(), "duckdns", DDNSConfig{Domain: "monpos"}, "mauvais", "203.0.113.10", ""); err == nil {
		t.Fatal("refus DuckDNS non détecté")
	}
}

func TestCloudflare(t *testing.T) {
	var put string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer jeton" {
			io.WriteString(w, `{"success":false,"errors":[{"message":"auth"}]}`)
			return
		}
		switch {
		case r.URL.Path == "/zones":
			io.WriteString(w, `{"success":true,"result":[{"id":"z1"}]}`)
		case r.URL.Path == "/zones/z1/dns_records" && r.Method == "GET":
			io.WriteString(w, `{"success":true,"result":[{"id":"r1","content":"198.51.100.7"}]}`)
		case strings.HasPrefix(r.URL.Path, "/zones/z1/dns_records/r1"):
			b, _ := io.ReadAll(r.Body)
			put = r.Method + " " + string(b)
			io.WriteString(w, `{"success":true,"result":{}}`)
		default:
			io.WriteString(w, `{"success":true,"result":[]}`)
		}
	}))
	defer srv.Close()
	u := NewUpdater()
	u.CloudflareAPI = srv.URL
	if _, err := u.Update(context.Background(), "cloudflare", DDNSConfig{Zone: "example.com", Record: "pos.example.com"}, "jeton", "203.0.113.10", "pos.example.com"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(put, "203.0.113.10") {
		t.Fatalf("mise à jour non envoyée : %q", put)
	}
	if _, err := u.Update(context.Background(), "cloudflare", DDNSConfig{Zone: "example.com"}, "faux", "203.0.113.10", "pos.example.com"); err == nil {
		t.Fatal("erreur d'authentification non détectée")
	}
}

func TestDynDNS2(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, _ := r.BasicAuth()
		if u != "moi" || p != "secret" {
			io.WriteString(w, "badauth")
			return
		}
		io.WriteString(w, "good "+r.URL.Query().Get("myip"))
	}))
	defer srv.Close()
	u := NewUpdater()
	cfg := DDNSConfig{Server: srv.URL, Username: "moi", Hostname: "pos.example.com"}
	msg, err := u.Update(context.Background(), "dyndns2", cfg, "secret", "203.0.113.10", "")
	if err != nil || !strings.Contains(msg, "good 203.0.113.10") {
		t.Fatal(msg, err)
	}
	if _, err := u.Update(context.Background(), "dyndns2", cfg, "faux", "203.0.113.10", ""); err == nil {
		t.Fatal("badauth non détecté")
	}
	if _, err := u.Update(context.Background(), "inconnu", cfg, "", "1.2.3.4", ""); err == nil {
		t.Fatal("fournisseur inconnu accepté")
	}
}
