// MARWA SERVER MANAGER — transforme un ordinateur Windows en serveur accessible depuis Internet.
//
// Usage :
//
//	marwa-server-manager [gui]             ouvre la console (démarre le moteur si le service ne tourne pas)
//	marwa-server-manager run               exécute le moteur au premier plan (console + proxy + surveillance)
//	marwa-server-manager service           point d'entrée du service Windows
//	marwa-server-manager install|uninstall|start|stop|status
//	marwa-server-manager diagnose [--external] [--json]
//	marwa-server-manager probe-server --listen :8099 --token JETON
//	marwa-server-manager reset-password --user admin --password MotDePasse1
//	marwa-server-manager version
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/helpmeniger/pos-wan/internal/api"
	"github.com/helpmeniger/pos-wan/internal/engine"
	"github.com/helpmeniger/pos-wan/internal/external"
	"github.com/helpmeniger/pos-wan/internal/logx"
	"github.com/helpmeniger/pos-wan/internal/monitor"
	"github.com/helpmeniger/pos-wan/internal/paths"
	"github.com/helpmeniger/pos-wan/internal/service"
	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

func main() {
	if service.IsService() {
		if err := service.Run(func(ctx context.Context) error { return runEngine(ctx, "", false) }); err != nil {
			os.Exit(1)
		}
		return
	}
	cmd := "gui"
	args := os.Args[1:]
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	if err := dispatch(cmd, args); err != nil {
		fmt.Fprintln(os.Stderr, "Erreur :", err)
		if cmd == "gui" && service.IsService() == false && os.Getenv("MARWA_NO_PAUSE") == "" && engine.IsWindows() {
			fmt.Fprintln(os.Stderr, "Appuyez sur Entrée pour fermer.")
			fmt.Scanln()
		}
		os.Exit(1)
	}
}

func dispatch(cmd string, args []string) error {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	home := fs.String("home", "", "dossier de données (par défaut : dossier de l'exécutable ou MARWA_HOME)")
	switch cmd {
	case "version", "--version", "-v":
		fmt.Println("MARWA SERVER MANAGER", engine.Version)
		return nil
	case "help", "-h", "--help":
		fmt.Println(usage)
		return nil
	case "run":
		noBrowser := fs.Bool("no-browser", false, "ne pas ouvrir le navigateur")
		if err := fs.Parse(args); err != nil {
			return err
		}
		return runForeground(*home, !*noBrowser)
	case "gui":
		if err := fs.Parse(args); err != nil {
			return err
		}
		return gui(*home)
	case "service":
		return service.Run(func(ctx context.Context) error { return runEngine(ctx, "", false) })
	case "install":
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if err := service.Install(exe, "service"); err != nil {
			return err
		}
		fmt.Println("Service installé (démarrage automatique, redémarrage en cas d'échec).")
		if err := service.Start(); err != nil {
			return err
		}
		fmt.Println("Service démarré. Console : http://127.0.0.1:" + consolePort(*home) + "/")
		return nil
	case "uninstall":
		if err := service.Uninstall(); err != nil {
			return err
		}
		fmt.Println("Service supprimé. Les données (base, certificats, sauvegardes, journaux) sont conservées.")
		return nil
	case "start":
		return service.Start()
	case "stop":
		return service.Stop()
	case "status":
		fmt.Println(service.Status())
		return nil
	case "diagnose":
		ext := fs.Bool("external", false, "inclure les tests depuis Internet")
		asJSON := fs.Bool("json", false, "sortie JSON")
		if err := fs.Parse(args); err != nil {
			return err
		}
		return diagnose(*home, *ext, *asJSON)
	case "probe-server":
		listen := fs.String("listen", ":8099", "adresse d'écoute")
		token := fs.String("token", os.Getenv("MARWA_PROBE_TOKEN"), "jeton partagé (16 caractères minimum)")
		cert := fs.String("cert", "", "certificat TLS (recommandé)")
		key := fs.String("key", "", "clé TLS")
		if err := fs.Parse(args); err != nil {
			return err
		}
		return probeServer(*listen, *token, *cert, *key)
	case "reset-password":
		user := fs.String("user", "admin", "identifiant")
		pw := fs.String("password", "", "nouveau mot de passe")
		if err := fs.Parse(args); err != nil {
			return err
		}
		e, closeFn, err := openEngine(*home, true)
		if err != nil {
			return err
		}
		defer closeFn()
		if err := api.ResetAdmin(e, *user, *pw); err != nil {
			return err
		}
		fmt.Println("Mot de passe réinitialisé pour", *user)
		return nil
	}
	return fmt.Errorf("commande inconnue %q\n%s", cmd, usage)
}

const usage = `MARWA SERVER MANAGER
  gui (par défaut)   ouvrir la console d'administration
  run                exécuter le moteur au premier plan
  install / uninstall / start / stop / status   gérer le service Windows
  diagnose [--external] [--json]                diagnostic en ligne de commande
  probe-server --listen :8099 --token JETON     sonde de contrôle extérieur (à installer sur un VPS)
  reset-password --user admin --password XXX    réinitialiser le compte administrateur
  version
Option commune : --home DOSSIER`

func layout(home string) (*paths.Layout, error) {
	l, err := paths.Resolve(home)
	if err != nil {
		return nil, err
	}
	return l, l.Ensure()
}

// openEngine builds the engine. noListen=true for short CLI commands.
func openEngine(home string, noListen bool) (*engine.Engine, func(), error) {
	l, err := layout(home)
	if err != nil {
		return nil, nil, err
	}
	var echo *os.File
	if !service.IsService() {
		echo = os.Stderr
	}
	lg, err := logx.New(l.Logs, writerOrNil(echo))
	if err != nil {
		return nil, nil, err
	}
	runner := sysexec.NewOSRunner(func(cmd string, d time.Duration, err error) {
		if err != nil {
			lg.Warn("commande", "Commande système en échec", "commande", cmd, "duree", d.String(), "erreur", err)
		} else {
			lg.Debug("commande", "Commande système", "commande", cmd, "duree", d.String())
		}
	})
	exe, _ := os.Executable()
	e, err := engine.New(engine.Options{Layout: l, Runner: runner, Log: lg, ExePath: exe, NoListen: noListen})
	if err != nil {
		lg.Close()
		return nil, nil, err
	}
	return e, func() { e.Close(); lg.Close() }, nil
}

type nopWriter struct{}

func (nopWriter) Write(p []byte) (int, error) { return len(p), nil }

func writerOrNil(f *os.File) interface{ Write([]byte) (int, error) } {
	if f == nil {
		return nopWriter{}
	}
	return f
}

// runEngine runs the whole engine until ctx is done. ready is called with the console URL.
func runEngine(ctx context.Context, home string, openBrowser bool) error {
	e, closeFn, err := openEngine(home, false)
	if err != nil {
		return err
	}
	defer closeFn()
	e.Log.Info("moteur", "Démarrage de MARWA SERVER MANAGER "+engine.Version, "dossier", e.L.Root, "service", service.IsService())
	e.SecureDirectories(ctx)
	e.Start(ctx)
	m := monitor.New(e)
	srv := api.New(e, m)
	url, err := srv.Listen(e.Int("admin.port", 8787))
	if err != nil {
		e.Log.Critical("console", "Port de la console indisponible", "erreur", err)
		return fmt.Errorf("console d'administration : %w", err)
	}
	e.Log.Info("console", "Console d'administration disponible", "url", url)
	fmt.Fprintln(os.Stderr, "Console d'administration :", url)
	if openBrowser {
		_ = service.OpenURL(url)
	}
	go m.Run(ctx)
	<-ctx.Done()
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(sctx)
	e.Log.Info("moteur", "Arrêt de MARWA SERVER MANAGER")
	return nil
}

func runForeground(home string, browser bool) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runEngine(ctx, home, browser)
}

func consolePort(home string) string {
	if p := os.Getenv("MARWA_ADMIN_PORT"); p != "" {
		return p
	}
	return "8787"
}

// gui opens the console. If the service is running it is reused, otherwise the engine is
// started in this process (elevated when possible: the configuration needs administrator rights).
func gui(home string) error {
	url := "http://127.0.0.1:" + consolePort(home) + "/"
	if alive(url) {
		return service.OpenURL(url)
	}
	st := service.Status()
	if st == "stopped" && service.IsAdmin() {
		if err := service.Start(); err == nil {
			for i := 0; i < 20 && !alive(url); i++ {
				time.Sleep(500 * time.Millisecond)
			}
			if alive(url) {
				return service.OpenURL(url)
			}
		}
	}
	if engine.IsWindows() && !service.IsAdmin() {
		if err := service.Elevate("gui"); err == nil {
			return nil
		}
		fmt.Fprintln(os.Stderr, "Élévation refusée : le moteur démarre sans droits administrateur (configuration réseau, pare-feu et service indisponibles).")
	}
	fmt.Println("MARWA SERVER MANAGER — moteur démarré dans cette fenêtre. Fermez-la (ou Ctrl+C) pour l'arrêter.")
	fmt.Println("Conseil : installez le service Windows (marwa-server-manager install) pour un fonctionnement permanent.")
	return runForeground(home, true)
}

func alive(url string) bool {
	c := http.Client{Timeout: 800 * time.Millisecond}
	r, err := c.Get(url + "api/auth/state")
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == 200
}

func diagnose(home string, ext, asJSON bool) error {
	e, closeFn, err := openEngine(home, true)
	if err != nil {
		return err
	}
	defer closeFn()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	d, _, err := e.RunDiagnostic(ctx, engine.CollectOptions{Kind: "full", External: ext, Router: true}, "ligne de commande")
	if err != nil {
		return err
	}
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(d)
	}
	fmt.Printf("Diagnostic #%d — état : %s — %s\n\n", d.ID, strings.ToUpper(d.Overall), d.Summary)
	for _, f := range d.Findings {
		fmt.Printf("[%s] %s (%s)\n", strings.ToUpper(f.Severity), f.Title, f.Component)
		if f.Cause != "" {
			fmt.Println("   Cause    :", f.Cause)
		}
		if f.Result != "" {
			fmt.Println("   Résultat :", f.Result)
		}
		if f.Solution != "" {
			fmt.Println("   Solution :", f.Solution)
		}
		if f.AutoFix {
			fmt.Println("   Réparation automatique possible depuis la console (après autorisation).")
		}
	}
	if d.Overall == "critical" || d.Overall == "error" {
		return errors.New("des problèmes ont été détectés")
	}
	return nil
}

func probeServer(listen, token, cert, key string) error {
	if len(token) < 16 {
		return errors.New("jeton trop court : 16 caractères minimum (--token ou MARWA_PROBE_TOKEN)")
	}
	srv := &http.Server{Addr: listen, Handler: external.ProbeHandler(token), ReadHeaderTimeout: 10 * time.Second}
	fmt.Println("Sonde MARWA à l'écoute sur", listen)
	if cert != "" {
		return srv.ListenAndServeTLS(filepath.Clean(cert), filepath.Clean(key))
	}
	fmt.Println("Attention : sans --cert/--key le jeton circule en clair ; placez la sonde derrière HTTPS.")
	return srv.ListenAndServe()
}
