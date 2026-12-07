package monitor

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/helpmeniger/pos-wan/internal/engine"
	"github.com/helpmeniger/pos-wan/internal/logx"
	"github.com/helpmeniger/pos-wan/internal/paths"
	"github.com/helpmeniger/pos-wan/internal/store"
	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

func newMonitor(t *testing.T) *Monitor {
	l := paths.New(t.TempDir())
	lg, _ := logx.New(l.Logs, io.Discard)
	e, err := engine.New(engine.Options{Layout: l, Runner: &sysexec.Fake{}, Log: lg, NoListen: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.Close(); lg.Close() })
	return New(e)
}

func TestTransitionsNotifyOnce(t *testing.T) {
	m := newMonitor(t)
	ctx := context.Background()
	if !m.set(ctx, "Application POS", "ok", "répond") {
		t.Fatal("premier état")
	}
	m.set(ctx, "Application POS", "error", "ne répond plus")
	m.set(ctx, "Application POS", "error", "ne répond plus") // no new notification
	m.set(ctx, "Application POS", "ok", "répond")
	items, _, err := m.E.Store.ListNotifications(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	levels := map[string]int{}
	for _, n := range items {
		levels[n.Level]++
	}
	if levels["critical"] != 1 || levels["info"] != 1 {
		t.Fatalf("notifications : %v", levels)
	}
}

func TestCheckAppDetectsStoppedApplication(t *testing.T) {
	m := newMonitor(t)
	ctx := context.Background()
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	a := &store.Application{Name: "POS", LocalURL: up.URL + "/", PublicHost: "pos.example.com", HTTPS: true, Enabled: true}
	if err := m.E.SaveApp(ctx, a, "test"); err != nil {
		t.Fatal(err)
	}
	m.checkApp(ctx, a)
	up.Close()
	m.checkApp(ctx, a)
	var st *CheckState
	for _, s := range m.States() {
		if s.Status == "error" {
			st = s
		}
	}
	if st == nil {
		t.Fatalf("arrêt de l'application non détecté : %+v", m.States())
	}
}
