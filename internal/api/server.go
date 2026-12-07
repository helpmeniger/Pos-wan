// Package api is the local administration API used by the graphical console.
// It listens on 127.0.0.1 only, requires an administrator session, checks the Host header
// (DNS rebinding protection) and a CSRF token on every modifying request.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/helpmeniger/pos-wan/internal/apps"
	"github.com/helpmeniger/pos-wan/internal/dnsmgr"
	"github.com/helpmeniger/pos-wan/internal/engine"
	"github.com/helpmeniger/pos-wan/internal/firewall"
	"github.com/helpmeniger/pos-wan/internal/monitor"
	"github.com/helpmeniger/pos-wan/internal/netinfo"
	"github.com/helpmeniger/pos-wan/internal/report"
	"github.com/helpmeniger/pos-wan/internal/store"
	"github.com/helpmeniger/pos-wan/internal/ui"
)

// Server is the console API.
type Server struct {
	E       *engine.Engine
	M       *monitor.Monitor
	sess    sessions
	jobs    jobs
	srv     *http.Server
	handler http.Handler
	Started time.Time
}

// New creates the API server.
func New(e *engine.Engine, m *monitor.Monitor) *Server {
	s := &Server{E: e, M: m, Started: time.Now()}
	s.handler = s.routes()
	return s
}

// Handler returns the HTTP handler (tests).
func (s *Server) Handler() http.Handler { return s.handler }

// Listen starts serving on 127.0.0.1:port.
func (s *Server) Listen(port int) (string, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return "", err
	}
	s.srv = &http.Server{Handler: s.handler, ReadHeaderTimeout: 10 * time.Second}
	go s.srv.Serve(ln)
	return "http://" + ln.Addr().String() + "/", nil
}

// Shutdown stops the API.
func (s *Server) Shutdown(ctx context.Context) {
	if s.srv != nil {
		s.srv.Shutdown(ctx)
	}
}

type ctxUser struct{}

func userOf(r *http.Request) string {
	if u, ok := r.Context().Value(ctxUser{}).(string); ok {
		return u
	}
	return "inconnu"
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(ui.Files, "static")
	mux.Handle("GET /", http.FileServer(http.FS(static)))

	// Authentication (no session required).
	mux.HandleFunc("GET /api/auth/state", s.authState)
	mux.HandleFunc("POST /api/auth/setup", s.authSetup)
	mux.HandleFunc("POST /api/auth/login", s.authLogin)

	p := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, s.protect(h)) }
	p("POST /api/auth/logout", s.authLogout)
	p("POST /api/auth/password", s.authPassword)

	p("GET /api/dashboard", s.dashboard)
	p("GET /api/jobs/{id}", s.job)
	p("GET /api/notifications", s.notifications)
	p("POST /api/notifications/read", s.notificationsRead)

	p("POST /api/diagnostics", s.runDiagnostic)
	p("GET /api/diagnostics", s.listDiagnostics)
	p("GET /api/diagnostics/{id}", s.getDiagnostic)
	p("GET /api/snapshot", s.snapshot)
	p("POST /api/findings/{id}/fix", s.fix)
	p("POST /api/fixes/apply-all", s.fixAll)
	p("POST /api/external-test", s.externalTest)

	p("GET /api/system", s.system)
	p("GET /api/network", s.network)
	p("POST /api/network/static-ip", s.staticIP)
	p("GET /api/publicip", s.publicIP)

	p("POST /api/router/discover", s.routerDiscover)
	p("POST /api/router/mappings", s.routerAdd)
	p("DELETE /api/router/mappings", s.routerDelete)
	p("GET /api/router/alternatives", s.alternatives)
	p("GET /api/ports", s.ports)
	p("GET /api/firewall", s.firewall)
	p("POST /api/firewall/allow-proxy", s.firewallAllow)
	p("DELETE /api/firewall/rules/{name}", s.firewallRemove)

	p("GET /api/apps", s.listApps)
	p("POST /api/apps", s.saveApp)
	p("PUT /api/apps/{id}", s.saveApp)
	p("DELETE /api/apps/{id}", s.deleteApp)
	p("POST /api/apps/{id}/publish", s.publishApp)
	p("POST /api/apps/{id}/test", s.testApp)
	p("POST /api/apps/detect", s.detectApps)

	p("GET /api/domains", s.listDomains)
	p("POST /api/domains", s.saveDomain)
	p("PUT /api/domains/{id}", s.saveDomain)
	p("DELETE /api/domains/{id}", s.deleteDomain)
	p("POST /api/domains/{id}/check", s.checkDomain)
	p("POST /api/domains/{id}/ddns", s.updateDDNS)
	p("GET /api/ddns/providers", s.ddnsProviders)

	p("GET /api/certificates", s.listCerts)
	p("POST /api/certificates/{host}/check", s.checkCert)
	p("POST /api/certificates/{host}/obtain", s.obtainCert)

	p("GET /api/monitor", s.monitorState)
	p("POST /api/monitor/run", s.monitorRun)

	p("GET /api/security", s.security)
	p("POST /api/security/killswitch", s.killSwitch)
	p("POST /api/security/unban", s.unban)

	p("GET /api/database", s.database)
	p("POST /api/database/integrity", s.dbIntegrity)
	p("POST /api/database/vacuum", s.dbVacuum)

	p("GET /api/logs", s.logs)
	p("GET /api/logs/export", s.exportLogs)
	p("GET /api/operations", s.operations)
	p("POST /api/operations/{id}/rollback", s.rollback)

	p("GET /api/reports", s.listReports)
	p("POST /api/reports", s.createReport)
	p("GET /api/reports/{id}/download", s.downloadReport)

	p("GET /api/backups", s.listBackups)
	p("POST /api/backups", s.createBackup)
	p("POST /api/backups/{id}/restore", s.restoreBackup)

	p("GET /api/settings", s.getSettings)
	p("PUT /api/settings", s.putSettings)
	p("PUT /api/settings/probe-token", s.putProbeToken)
	return s.base(mux)
}

// base applies Host validation and security headers to every request.
func (s *Server) base(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !localHost(r.Host) {
			http.Error(w, "hôte non autorisé", http.StatusMisdirectedRequest)
			return
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; frame-ancestors 'none'")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// protect requires a valid session and, for modifying methods, the CSRF token.
func (s *Server) protect(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			fail(w, http.StatusUnauthorized, errors.New("authentification requise"))
			return
		}
		ss := s.sess.get(c.Value)
		if ss == nil {
			fail(w, http.StatusUnauthorized, errors.New("session expirée"))
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !sameToken(r.Header.Get(csrfHeader), ss.csrf) {
			fail(w, http.StatusForbidden, errors.New("jeton CSRF invalide"))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxUser{}, ss.user)))
	})
}

func send(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Slice && rv.IsNil() {
		v = []any{} // empty lists are [] (never null) for the console
	}
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func bad(w http.ResponseWriter, err error) {
	code := http.StatusBadRequest
	if errors.Is(err, store.ErrNotFound) {
		code = http.StatusNotFound
	}
	fail(w, code, err)
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("requête invalide: %v", err)
	}
	return nil
}

func idOf(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

// confirmed checks the explicit administrator authorization for sensitive operations.
func confirmed(r *http.Request) bool { return r.URL.Query().Get("confirm") == "yes" }

var errConfirm = errors.New("cette opération modifie la configuration : une autorisation explicite de l'administrateur est requise (confirm=yes)")

// ---------- auth ----------

func (s *Server) authState(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"setup_required": s.E.Store.AdminCount(r.Context()) == 0, "authenticated": false, "version": engine.Version}
	if c, err := r.Cookie(cookieName); err == nil {
		if ss := s.sess.get(c.Value); ss != nil {
			out["authenticated"], out["user"], out["csrf"] = true, ss.user, ss.csrf
		}
	}
	send(w, out)
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) startSession(w http.ResponseWriter, user string) {
	id, ss := s.sess.create(user)
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: id, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: int(sessionTTL.Seconds())})
	send(w, map[string]any{"user": user, "csrf": ss.csrf})
}

func (s *Server) authSetup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if s.E.Store.AdminCount(ctx) > 0 {
		fail(w, http.StatusConflict, errors.New("un administrateur existe déjà"))
		return
	}
	var c credentials
	if err := decode(r, &c); err != nil {
		bad(w, err)
		return
	}
	c.Username = strings.TrimSpace(c.Username)
	if len(c.Username) < 3 {
		bad(w, errors.New("identifiant trop court"))
		return
	}
	if err := ValidatePassword(c.Password); err != nil {
		bad(w, err)
		return
	}
	h, err := hashPassword(c.Password)
	if err == nil {
		err = s.E.Store.SetAdmin(ctx, c.Username, h)
	}
	if err != nil {
		bad(w, err)
		return
	}
	s.E.Store.AddOperation(ctx, &store.Operation{Actor: c.Username, Category: "sécurité", Action: "Création du compte administrateur", Status: "succès"})
	s.startSession(w, c.Username)
}

func (s *Server) authLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ip := remoteIP(r)
	if s.E.Store.FailedLoginsSince(ctx, ip, time.Now().Add(-lockoutWindow)) >= maxFailures {
		s.E.Store.AddSecurityEvent(ctx, ip, "console", "connexion_bloquee", "trop de tentatives")
		fail(w, http.StatusTooManyRequests, errors.New("trop de tentatives échouées : réessayez dans 15 minutes"))
		return
	}
	var c credentials
	if err := decode(r, &c); err != nil {
		bad(w, err)
		return
	}
	u, err := s.E.Store.GetAdmin(ctx, strings.TrimSpace(c.Username))
	ok := err == nil && checkPassword(u.PasswordHash, c.Password)
	if err != nil {
		checkPassword("$2a$12$C6UzMDM.H6dfI/f/IKcEeO5rN0Q/z0xvJYb5tXyWkA5bU9cX3bnGa", c.Password) // constant time
	}
	s.E.Store.AddLoginAttempt(ctx, ip, c.Username, ok)
	if !ok {
		s.E.Log.Warn("sécurité", "Échec de connexion à la console", "ip", ip, "utilisateur", c.Username)
		time.Sleep(400 * time.Millisecond)
		fail(w, http.StatusUnauthorized, errors.New("identifiant ou mot de passe incorrect"))
		return
	}
	s.E.Store.TouchAdminLogin(ctx, u.Username)
	s.E.Log.Info("sécurité", "Connexion à la console", "ip", ip, "utilisateur", u.Username)
	s.startSession(w, u.Username)
}

func (s *Server) authLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		s.sess.drop(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1})
	send(w, map[string]bool{"ok": true})
}

func (s *Server) authPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Old string `json:"old"`
		New string `json:"new"`
	}
	if err := decode(r, &in); err != nil {
		bad(w, err)
		return
	}
	u, err := s.E.Store.GetAdmin(r.Context(), userOf(r))
	if err != nil || !checkPassword(u.PasswordHash, in.Old) {
		fail(w, http.StatusForbidden, errors.New("mot de passe actuel incorrect"))
		return
	}
	if err := ValidatePassword(in.New); err != nil {
		bad(w, err)
		return
	}
	h, _ := hashPassword(in.New)
	if err := s.E.Store.SetAdmin(r.Context(), u.Username, h); err != nil {
		bad(w, err)
		return
	}
	s.E.Store.AddOperation(r.Context(), &store.Operation{Actor: u.Username, Category: "sécurité", Action: "Changement du mot de passe administrateur", Status: "succès"})
	s.sess.dropAll()
	send(w, map[string]bool{"ok": true})
}

// ResetAdmin resets the administrator password (command line, local administrator only).
func ResetAdmin(e *engine.Engine, user, password string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}
	h, err := hashPassword(password)
	if err != nil {
		return err
	}
	return e.Store.SetAdmin(context.Background(), user, h)
}

// ---------- dashboard, jobs, notifications ----------

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	d := s.E.Dashboard(r.Context())
	_, unread, _ := s.E.Store.ListNotifications(r.Context(), 1)
	send(w, map[string]any{"dashboard": d, "unread": unread, "monitor_last": s.M.LastRun()})
}

func (s *Server) job(w http.ResponseWriter, r *http.Request) {
	j := s.jobs.get(r.PathValue("id"))
	if j == nil {
		fail(w, http.StatusNotFound, errors.New("tâche inconnue"))
		return
	}
	send(w, j)
}

func (s *Server) notifications(w http.ResponseWriter, r *http.Request) {
	list, unread, err := s.E.Store.ListNotifications(r.Context(), 200)
	if err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]any{"items": list, "unread": unread})
}

func (s *Server) notificationsRead(w http.ResponseWriter, r *http.Request) {
	s.E.Store.MarkNotificationsRead(r.Context())
	send(w, map[string]bool{"ok": true})
}

// ---------- diagnostics ----------

func (s *Server) runDiagnostic(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	opts := engine.CollectOptions{Kind: "full", Router: true, Speed: r.URL.Query().Get("speed") == "1"}
	if kind == "quick" {
		opts = engine.CollectOptions{Kind: "quick"}
	}
	if j := s.jobs.running("diagnostic"); j != nil {
		send(w, j)
		return
	}
	user := userOf(r)
	send(w, s.jobs.start("diagnostic", func(ctx context.Context) (any, error) {
		d, _, err := s.E.RunDiagnostic(ctx, opts, user)
		if err != nil {
			return nil, err
		}
		return s.E.Store.GetDiagnostic(ctx, d.ID)
	}))
}

func (s *Server) externalTest(w http.ResponseWriter, r *http.Request) {
	isp := r.URL.Query().Get("allow_temp_port") == "1"
	if isp && !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	if j := s.jobs.running("diagnostic"); j != nil {
		send(w, j)
		return
	}
	user := userOf(r)
	send(w, s.jobs.start("diagnostic", func(ctx context.Context) (any, error) {
		d, _, err := s.E.RunDiagnostic(ctx, engine.CollectOptions{Kind: "external", Router: true, External: true, ISPTest: isp}, user)
		if err != nil {
			return nil, err
		}
		return s.E.Store.GetDiagnostic(ctx, d.ID)
	}))
}

func (s *Server) listDiagnostics(w http.ResponseWriter, r *http.Request) {
	l, err := s.E.Store.ListDiagnostics(r.Context(), 100)
	if err != nil {
		bad(w, err)
		return
	}
	send(w, l)
}

func (s *Server) getDiagnostic(w http.ResponseWriter, r *http.Request) {
	var d *store.Diagnostic
	var err error
	if r.PathValue("id") == "latest" {
		d, err = s.E.Store.LatestDiagnostic(r.Context(), "")
	} else {
		d, err = s.E.Store.GetDiagnostic(r.Context(), idOf(r))
	}
	if err != nil {
		bad(w, err)
		return
	}
	out := map[string]any{"diagnostic": d}
	var snap map[string]any
	if json.Unmarshal([]byte(d.Data), &snap) == nil {
		out["trees"] = snap["trees"]
	}
	for _, f := range d.Findings {
		if f.AutoFix {
			f.FixResult = strings.TrimSpace(f.FixResult)
		}
	}
	fixes := map[string]string{}
	for _, f := range d.Findings {
		if f.AutoFix {
			fixes[f.FixID] = engine.FixDescription(f.FixID)
		}
	}
	out["fix_descriptions"] = fixes
	d.Data = ""
	send(w, out)
}

func (s *Server) snapshot(w http.ResponseWriter, r *http.Request) {
	l := s.E.Last()
	if l == nil {
		fail(w, http.StatusNotFound, errors.New("aucun diagnostic : lancez une analyse"))
		return
	}
	send(w, l)
}

func (s *Server) fix(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	id, user := idOf(r), userOf(r)
	send(w, s.jobs.start("fix", func(ctx context.Context) (any, error) { return s.E.ApplyFix(ctx, id, user) }))
}

func (s *Server) fixAll(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	var in struct {
		FindingIDs []int64 `json:"finding_ids"`
	}
	if err := decode(r, &in); err != nil {
		bad(w, err)
		return
	}
	user := userOf(r)
	send(w, s.jobs.start("fix", func(ctx context.Context) (any, error) {
		var outs []*engine.FixOutcome
		for _, id := range in.FindingIDs {
			o, err := s.E.ApplyFix(ctx, id, user)
			if err != nil {
				o = &engine.FixOutcome{FindingID: id, Status: "failed", Message: err.Error()}
			}
			outs = append(outs, o)
		}
		return outs, nil
	}))
}

// ---------- system & network ----------

func (s *Server) system(w http.ResponseWriter, r *http.Request) {
	i, err := s.E.Sys.Collect(r.Context())
	if err != nil {
		bad(w, err)
		return
	}
	send(w, i)
}

func (s *Server) network(w http.ResponseWriter, r *http.Request) {
	ni, err := s.E.Net.Collect(r.Context())
	if err != nil {
		bad(w, err)
		return
	}
	gw := ""
	if ni.Primary != nil {
		gw = ni.Primary.Gateway
	}
	c := s.E.Tester.Test(r.Context(), gw, r.URL.Query().Get("speed") == "1")
	hist, _ := s.E.Store.IPHistory(r.Context(), 50)
	send(w, map[string]any{"network": ni, "connectivity": c, "ip_history": hist})
}

func (s *Server) publicIP(w http.ResponseWriter, r *http.Request) {
	send(w, s.E.PublicIP.Detect(r.Context()))
}

func (s *Server) staticIP(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	var cfg netinfo.StaticConfig
	if err := decode(r, &cfg); err != nil {
		bad(w, err)
		return
	}
	user := userOf(r)
	send(w, s.jobs.start("network", func(ctx context.Context) (any, error) {
		id, err := s.E.ApplyStaticConfig(ctx, &cfg, user)
		return map[string]any{"operation_id": id}, err
	}))
}

// ---------- router, ports, firewall ----------

func (s *Server) routerDiscover(w http.ResponseWriter, r *http.Request) {
	send(w, s.jobs.start("router", func(ctx context.Context) (any, error) {
		info, an, steps, err := s.E.DiscoverRouter(ctx)
		return map[string]any{"router": info, "nat": an, "manual_steps": steps, "http_port": s.E.HTTPPort, "https_port": s.E.HTTPSPort}, err
	}))
}

type mappingIn struct {
	Method   string `json:"method"`
	External int    `json:"external"`
	Internal int    `json:"internal"`
}

func (s *Server) routerAdd(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	var in mappingIn
	if err := decode(r, &in); err != nil {
		bad(w, err)
		return
	}
	user := userOf(r)
	send(w, s.jobs.start("router", func(ctx context.Context) (any, error) {
		return s.E.AddRouterMapping(ctx, in.External, in.Internal, user)
	}))
}

func (s *Server) routerDelete(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	var in mappingIn
	if err := decode(r, &in); err != nil {
		bad(w, err)
		return
	}
	user := userOf(r)
	send(w, s.jobs.start("router", func(ctx context.Context) (any, error) {
		return map[string]bool{"ok": true}, s.E.DeleteRouterMapping(ctx, in.Method, in.External, in.Internal, user)
	}))
}

func (s *Server) alternatives(w http.ResponseWriter, r *http.Request) { send(w, engine.Alternatives()) }

func (s *Server) ports(w http.ResponseWriter, r *http.Request) {
	ls, err := s.E.Ports.Listeners(r.Context())
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	cfg, _ := s.E.Store.ListPorts(r.Context())
	send(w, map[string]any{"listeners": ls, "configured": cfg, "error": errMsg, "http_port": s.E.HTTPPort, "https_port": s.E.HTTPSPort,
		"database_ports": firewall.DatabasePorts})
}

func (s *Server) firewall(w http.ResponseWriter, r *http.Request) {
	st, err := s.E.FW.Status(r.Context(), []int{s.E.HTTPPort, s.E.HTTPSPort, 80, 443, 3306, 3389})
	if err != nil {
		bad(w, err)
		return
	}
	send(w, st)
}

func (s *Server) firewallAllow(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	if !engine.IsWindows() {
		bad(w, engine.ErrNotWindows)
		return
	}
	if _, _, err := s.E.Backup.Create(r.Context(), "avant-modification", "pare-feu"); err != nil {
		bad(w, err)
		return
	}
	id, err := s.E.AllowProxyPorts(r.Context(), userOf(r))
	if err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]any{"operation_id": id})
}

func (s *Server) firewallRemove(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	name := r.PathValue("name")
	err := s.E.FW.RemoveRule(r.Context(), name)
	s.E.Store.AddOperation(r.Context(), &store.Operation{Actor: userOf(r), Category: "pare-feu", Action: "Suppression d'une règle", Target: name, Status: map[bool]string{true: "succès", false: "échec"}[err == nil]})
	if err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]bool{"ok": true})
}

// ---------- applications ----------

func (s *Server) listApps(w http.ResponseWriter, r *http.Request) {
	l, err := s.E.Store.ListApps(r.Context())
	if err != nil {
		bad(w, err)
		return
	}
	if l == nil {
		l = []*store.Application{}
	}
	send(w, map[string]any{"apps": l, "default_blocked": apps.DefaultBlockedPaths})
}

func (s *Server) saveApp(w http.ResponseWriter, r *http.Request) {
	var a store.Application
	if err := decode(r, &a); err != nil {
		bad(w, err)
		return
	}
	a.ID = 0
	if r.Method == http.MethodPut {
		a.ID = idOf(r)
		old, err := s.E.Store.GetApp(r.Context(), a.ID)
		if err != nil {
			bad(w, err)
			return
		}
		if a.Enabled && !old.Enabled && !confirmed(r) {
			fail(w, http.StatusPreconditionRequired, errConfirm)
			return
		}
	} else if a.Enabled && !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	if err := s.E.SaveApp(r.Context(), &a, userOf(r)); err != nil {
		bad(w, err)
		return
	}
	send(w, a)
}

func (s *Server) deleteApp(w http.ResponseWriter, r *http.Request) {
	if err := s.E.DeleteApp(r.Context(), idOf(r), userOf(r)); err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]bool{"ok": true})
}

func (s *Server) publishApp(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if err := decode(r, &in); err != nil {
		bad(w, err)
		return
	}
	if in.Enabled && !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	a, err := s.E.SetAppPublished(r.Context(), idOf(r), in.Enabled, userOf(r))
	if err != nil {
		bad(w, err)
		return
	}
	send(w, a)
}

func (s *Server) testApp(w http.ResponseWriter, r *http.Request) {
	id := idOf(r)
	send(w, s.jobs.start("app-test", func(ctx context.Context) (any, error) {
		f, tree, fs, err := s.E.TestApp(ctx, id)
		return map[string]any{"facts": f, "tree": tree, "findings": fs}, err
	}))
}

func (s *Server) detectApps(w http.ResponseWriter, r *http.Request) {
	send(w, s.jobs.start("detect", func(ctx context.Context) (any, error) { return s.E.DetectApps(ctx) }))
}

// ---------- domains ----------

func (s *Server) listDomains(w http.ResponseWriter, r *http.Request) {
	l, err := s.E.Store.ListDomains(r.Context())
	if err != nil {
		bad(w, err)
		return
	}
	if l == nil {
		l = []*store.Domain{}
	}
	send(w, l)
}

func (s *Server) saveDomain(w http.ResponseWriter, r *http.Request) {
	var in engine.DomainInput
	if err := decode(r, &in); err != nil {
		bad(w, err)
		return
	}
	in.ID = 0
	if r.Method == http.MethodPut {
		in.ID = idOf(r)
	}
	d, err := s.E.SaveDomain(r.Context(), &in, userOf(r))
	if err != nil {
		bad(w, err)
		return
	}
	send(w, d)
}

func (s *Server) deleteDomain(w http.ResponseWriter, r *http.Request) {
	if err := s.E.DeleteDomain(r.Context(), idOf(r), userOf(r)); err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]bool{"ok": true})
}

func (s *Server) checkDomain(w http.ResponseWriter, r *http.Request) {
	id := idOf(r)
	send(w, s.jobs.start("dns", func(ctx context.Context) (any, error) { return s.E.CheckDomain(ctx, id) }))
}

func (s *Server) updateDDNS(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	id, user := idOf(r), userOf(r)
	send(w, s.jobs.start("dns", func(ctx context.Context) (any, error) {
		msg, err := s.E.UpdateDDNS(ctx, id, user)
		return map[string]string{"message": msg}, err
	}))
}

func (s *Server) ddnsProviders(w http.ResponseWriter, r *http.Request) { send(w, dnsmgr.Providers) }

// ---------- certificates ----------

func (s *Server) listCerts(w http.ResponseWriter, r *http.Request) {
	l, err := s.E.Store.ListCerts(r.Context())
	if err != nil {
		bad(w, err)
		return
	}
	if l == nil {
		l = []*store.CertRecord{}
	}
	cfg := s.E.Proxy.Config()
	send(w, map[string]any{"certificates": l, "email": cfg.Email, "staging": cfg.Staging, "storage": s.E.L.Certificates})
}

func (s *Server) checkCert(w http.ResponseWriter, r *http.Request) {
	host := r.PathValue("host")
	send(w, s.jobs.start("cert", func(ctx context.Context) (any, error) { return s.E.InspectCertificate(ctx, host), nil }))
}

func (s *Server) obtainCert(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	host, user := r.PathValue("host"), userOf(r)
	send(w, s.jobs.start("cert", func(ctx context.Context) (any, error) {
		if err := s.E.ObtainCertificate(ctx, host, user); err != nil {
			return nil, err
		}
		return s.E.InspectCertificate(ctx, host), nil
	}))
}

// ---------- monitoring & security ----------

func (s *Server) monitorState(w http.ResponseWriter, r *http.Request) {
	ms, _ := s.E.Store.Metrics(r.Context(), time.Now().Add(-24*time.Hour))
	send(w, map[string]any{"states": s.M.States(), "last_run": s.M.LastRun(), "metrics": ms, "enabled": s.E.Bool("monitor.enabled"), "interval": s.E.Int("monitor.interval", 60)})
}

func (s *Server) monitorRun(w http.ResponseWriter, r *http.Request) {
	send(w, s.jobs.start("monitor", func(ctx context.Context) (any, error) { s.M.Cycle(ctx); return s.M.States(), nil }))
}

func (s *Server) security(w http.ResponseWriter, r *http.Request) {
	ev, _ := s.E.Store.ListSecurityEvents(r.Context(), 300)
	var exposure []map[string]any
	if l := s.E.Last(); l != nil {
		for _, li := range l.Listeners {
			if _, db := firewall.DatabasePorts[li.Port]; db && li.Exposed() {
				exposure = append(exposure, map[string]any{"port": li.Port, "process": li.Process, "address": li.Address, "kind": firewall.DatabasePorts[li.Port]})
			}
			if n, sens := firewall.SensitivePorts[li.Port]; sens && li.Exposed() {
				exposure = append(exposure, map[string]any{"port": li.Port, "process": li.Process, "address": li.Address, "kind": n})
			}
		}
	}
	send(w, map[string]any{"events": ev, "bans": s.E.Proxy.Guard.Bans(), "kill_switch": s.E.Proxy.Suspended(), "exposure": exposure,
		"proxy": s.E.Proxy.Status(), "rate_rps": s.E.Int("security.rate_rps", 25), "ban_minutes": s.E.Int("security.ban_minutes", 30)})
}

func (s *Server) killSwitch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if err := decode(r, &in); err != nil {
		bad(w, err)
		return
	}
	if err := s.E.SetKillSwitch(r.Context(), in.Enabled, userOf(r)); err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]bool{"kill_switch": in.Enabled})
}

func (s *Server) unban(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IP string `json:"ip"`
	}
	if err := decode(r, &in); err != nil {
		bad(w, err)
		return
	}
	s.E.Proxy.Guard.Unban(in.IP)
	s.E.Store.AddOperation(r.Context(), &store.Operation{Actor: userOf(r), Category: "sécurité", Action: "Levée d'un bannissement", Target: in.IP, Status: "succès"})
	send(w, map[string]bool{"ok": true})
}

// ---------- database ----------

func (s *Server) database(w http.ResponseWriter, r *http.Request) {
	stats, _ := s.E.Store.TableStats(r.Context())
	v, _ := s.E.Store.SchemaVersion(r.Context())
	var size int64
	if st, err := os.Stat(s.E.Store.Path()); err == nil {
		size = st.Size()
	}
	send(w, map[string]any{"path": s.E.Store.Path(), "size": size, "schema_version": v, "expected_version": store.LatestVersion(), "tables": stats,
		"protection": s.E.Vault.P.Name(), "layout": s.E.L})
}

func (s *Server) dbIntegrity(w http.ResponseWriter, r *http.Request) {
	res, err := s.E.Store.Integrity(r.Context())
	if err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]string{"result": res})
}

func (s *Server) dbVacuum(w http.ResponseWriter, r *http.Request) {
	if _, _, err := s.E.Backup.Create(r.Context(), "automatique", "avant compactage"); err != nil {
		bad(w, err)
		return
	}
	err := s.E.Store.Vacuum(r.Context())
	s.E.Store.AddOperation(r.Context(), &store.Operation{Actor: userOf(r), Category: "base de données", Action: "Compactage de la base interne", Status: map[bool]string{true: "succès", false: "échec"}[err == nil]})
	if err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]bool{"ok": true})
}

// ---------- logs, operations ----------

func (s *Server) logs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 2000 {
		limit = 300
	}
	ev, err := s.E.Store.ListEvents(r.Context(), q.Get("level"), q.Get("source"), limit)
	if err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]any{"events": ev, "files": s.E.LogFiles()})
}

func (s *Server) exportLogs(w http.ResponseWriter, r *http.Request) {
	ev, _ := s.E.Store.ListEvents(r.Context(), "", "", 20000)
	ops, _ := s.E.Store.ListOperations(r.Context(), 20000)
	var buf bytes.Buffer
	if err := report.ExportLogs(&buf, s.E.LogFiles(), ev, ops); err != nil {
		bad(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="marwa-journaux-`+time.Now().Format("20060102-150405")+`.zip"`)
	w.Write(buf.Bytes())
	s.E.Store.AddOperation(r.Context(), &store.Operation{Actor: userOf(r), Category: "journaux", Action: "Export des journaux techniques", Status: "succès"})
}

func (s *Server) operations(w http.ResponseWriter, r *http.Request) {
	l, err := s.E.Store.ListOperations(r.Context(), 500)
	if err != nil {
		bad(w, err)
		return
	}
	send(w, l)
}

func (s *Server) rollback(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	id, user := idOf(r), userOf(r)
	send(w, s.jobs.start("rollback", func(ctx context.Context) (any, error) {
		return map[string]bool{"ok": true}, s.E.RollbackOperation(ctx, id, user)
	}))
}

// ---------- reports ----------

func (s *Server) listReports(w http.ResponseWriter, r *http.Request) {
	l, err := s.E.Store.ListReports(r.Context())
	if err != nil {
		bad(w, err)
		return
	}
	send(w, l)
}

func (s *Server) createReport(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.URL.Query().Get("diagnostic"), 10, 64)
	user := userOf(r)
	send(w, s.jobs.start("report", func(ctx context.Context) (any, error) { return s.E.GenerateReport(ctx, id, user) }))
}

func (s *Server) downloadReport(w http.ResponseWriter, r *http.Request) {
	rec, err := s.E.Store.GetReport(r.Context(), idOf(r))
	if err != nil {
		bad(w, err)
		return
	}
	if !strings.HasPrefix(filepath.Clean(rec.Path), filepath.Clean(s.E.L.Reports)) {
		fail(w, http.StatusForbidden, errors.New("chemin non autorisé"))
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filepath.Base(rec.Path)+`"`)
	http.ServeFile(w, r, rec.Path)
}

// ---------- backups ----------

func (s *Server) listBackups(w http.ResponseWriter, r *http.Request) {
	l, err := s.E.Store.ListBackups(r.Context())
	if err != nil {
		bad(w, err)
		return
	}
	send(w, l)
}

func (s *Server) createBackup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Note string `json:"note"`
	}
	decode(r, &in)
	user := userOf(r)
	send(w, s.jobs.start("backup", func(ctx context.Context) (any, error) { return s.E.CreateBackup(ctx, in.Note, user) }))
}

func (s *Server) restoreBackup(w http.ResponseWriter, r *http.Request) {
	if !confirmed(r) {
		fail(w, http.StatusPreconditionRequired, errConfirm)
		return
	}
	var in struct {
		Parts []string `json:"parts"`
	}
	if err := decode(r, &in); err != nil || len(in.Parts) == 0 {
		bad(w, errors.New("indiquez les éléments à restaurer (database, firewall)"))
		return
	}
	id, user := idOf(r), userOf(r)
	send(w, s.jobs.start("restore", func(ctx context.Context) (any, error) {
		return map[string]bool{"ok": true}, s.E.RestoreBackup(ctx, id, in.Parts, user)
	}))
}

// ---------- settings ----------

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	send(w, map[string]any{"settings": s.E.Settings(r.Context()), "home": s.E.L.Root, "exe": s.E.ExePath, "version": engine.Version})
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	var in map[string]string
	if err := decode(r, &in); err != nil {
		bad(w, err)
		return
	}
	if err := s.E.SaveSettings(r.Context(), in, userOf(r)); err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]any{"settings": s.E.Settings(r.Context()), "restart_required": in["proxy.http_port"] != "" || in["proxy.https_port"] != "" || in["acme.email"] != "" || in["acme.staging"] != ""})
}

func (s *Server) putProbeToken(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if err := decode(r, &in); err != nil {
		bad(w, err)
		return
	}
	if err := s.E.SetProbeToken(r.Context(), in.Token, userOf(r)); err != nil {
		bad(w, err)
		return
	}
	send(w, map[string]bool{"ok": true})
}
