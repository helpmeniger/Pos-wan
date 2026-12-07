package external

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fixed struct {
	status string
	err    error
}

func (f fixed) Name() string { return "fixe-" + f.status }
func (f fixed) Check(_ context.Context, t Target) (*Result, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &Result{Provider: f.Name(), Target: t, Status: f.status}, nil
}

func TestCombineNeverClaimsWithoutConfirmation(t *testing.T) {
	tg := Target{Kind: "tcp", Host: "203.0.113.10", Port: 443}
	if r := Combine(context.Background(), nil, tg); r.Status != "unverified" {
		t.Fatalf("sans point de contrôle : %s", r.Status)
	}
	if r := Combine(context.Background(), []Checker{fixed{err: errors.New("hors service")}}, tg); r.Status != "unverified" {
		t.Fatalf("erreur : %s", r.Status)
	}
	if r := Combine(context.Background(), []Checker{fixed{status: "unreachable"}, fixed{err: errors.New("x")}}, tg); r.Status != "unreachable" {
		t.Fatalf("injoignable : %s", r.Status)
	}
	if r := Combine(context.Background(), []Checker{fixed{status: "unreachable"}, fixed{status: "reachable"}}, tg); r.Status != "reachable" {
		t.Fatalf("confirmé : %s", r.Status)
	}
}

func TestProbeServerAndClient(t *testing.T) {
	// the "public server": answers the token on the probe path
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/marwa-probe/abc" {
			io.WriteString(w, "MARWA-OK abc")
			return
		}
		w.WriteHeader(401) // e.g. a router admin page
	}))
	defer site.Close()
	host, port := splitHP(t, site.URL)
	probe := httptest.NewServer(ProbeHandler("jeton-de-sonde-123456"))
	defer probe.Close()

	c := &ProbeClient{URL: probe.URL, Token: "jeton-de-sonde-123456"}
	r, err := c.Check(context.Background(), Target{Kind: "http", Host: host, Port: port, Path: "/.well-known/marwa-probe/abc", ExpectToken: "MARWA-OK abc"})
	if err != nil || r.Status != "reachable" || !r.TokenMatch {
		t.Fatalf("%+v %v", r, err)
	}
	// another device answers: not ours
	r, _ = c.Check(context.Background(), Target{Kind: "http", Host: host, Port: port, Path: "/", ExpectToken: "MARWA-OK abc"})
	if r.Status != "unreachable" || r.TokenMatch || !strings.Contains(r.Nodes[0].Detail, "autre équipement") {
		t.Fatalf("autre équipement : %+v", r)
	}
	// closed port
	r, _ = c.Check(context.Background(), Target{Kind: "tcp", Host: "127.0.0.1", Port: 1})
	if r.Status != "unreachable" {
		t.Fatalf("port fermé : %+v", r)
	}
	// wrong token
	bad := &ProbeClient{URL: probe.URL, Token: "faux"}
	if _, err := bad.Check(context.Background(), Target{Kind: "tcp", Host: host, Port: port}); err == nil {
		t.Fatal("jeton invalide accepté")
	}
}

func TestCheckHostClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(r.URL.Path, "/check-tcp"):
			io.WriteString(w, `{"ok":1,"request_id":"r1"}`)
		case r.URL.Path == "/check-result/r1":
			io.WriteString(w, `{"fr1.node.check-host.net":[{"time":0.05,"address":"203.0.113.10"}],"us1.node.check-host.net":[{"error":"Connection timed out"}]}`)
		}
	}))
	defer srv.Close()
	c := &CheckHost{BaseURL: srv.URL, HTTP: srv.Client(), MaxNodes: 3, Poll: 10 * time.Millisecond, Wait: time.Second}
	r, err := c.Check(context.Background(), Target{Kind: "tcp", Host: "203.0.113.10", Port: 443})
	if err != nil || r.Status != "reachable" || len(r.Nodes) != 2 {
		t.Fatalf("%+v %v", r, err)
	}
}

func splitHP(t *testing.T, u string) (string, int) {
	t.Helper()
	hp := strings.TrimPrefix(u, "http://")
	i := strings.LastIndex(hp, ":")
	var p int
	for _, ch := range hp[i+1:] {
		p = p*10 + int(ch-'0')
	}
	return hp[:i], p
}
