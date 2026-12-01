//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"marwa/guardian/internal/core"
	"marwa/guardian/internal/platform"
)

const (
	serviceName = "MarwaGuardian"
	runKey      = `SOFTWARE\Microsoft\Windows\CurrentVersion\Run`
	runValue    = "MarwaGuardianNotificateur"
	notifierExe = "MarwaGuardian-Notificateur.exe"
)

// ------------------------------------------------------------------------------------------------ service

type handler struct{}

func (handler) Execute(args []string, req <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx) }()
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for {
		select {
		case err := <-done:
			cancel()
			if err != nil {
				return true, 1 // arrêt anormal : Windows relance le service (actions de récupération)
			}
			return false, 0
		case c := <-req:
			switch c.Cmd {
			case svc.Interrogate:
				status <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending}
				cancel()
				select {
				case <-done:
				case <-time.After(10 * time.Second):
				}
				return false, 0
			}
		}
	}
}

func runService() error {
	inService, err := svc.IsWindowsService()
	if err != nil {
		return err
	}
	if !inService {
		return errors.New("cette commande est lancée par Windows ; pour un essai, utilisez « guardian run »")
	}
	return svc.Run(serviceName, handler{})
}

// ------------------------------------------------------------------------------------------------ installation

func hiddenCmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}

func run(name string, args ...string) error {
	out, err := hiddenCmd(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s : %v — %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// install : installe ou met à jour le service (démarrage automatique avec Windows, relancé s'il s'arrête), le
// notificateur à l'ouverture de session, puis démarre le service et vérifie qu'il tourne. Exige les droits
// administrateur. Appelé par l'installateur (Installer-MARWA-GUARDIAN.exe).
//
// Compte du service : LocalSystem. Le compte virtuel « NT SERVICE\MarwaGuardian » prévu au départ ne pouvait pas lire
// de façon fiable le journal Système, lancer le test de restauration ni écrire sur les clés USB : la surveillance
// s'arrêtait en silence. Le service reste local (console sur 127.0.0.1 avec mot de passe) et ne s'expose pas au réseau.
func install() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("droits administrateur nécessaires (clic droit → Exécuter en tant qu'administrateur) : %w", err)
	}
	defer m.Disconnect()
	dir := platform.DataDir()
	if err := os.MkdirAll(filepath.Join(dir, "notificateur"), 0o750); err != nil {
		return err
	}
	// Dossier de données : SYSTEM et Administrateurs seulement ; « notificateur » lisible par les utilisateurs
	// (port et jeton de lecture des alertes, rien d'autre)
	for _, st := range [][]string{
		{"icacls", dir, "/inheritance:r", "/grant:r", "*S-1-5-18:(OI)(CI)F", "*S-1-5-32-544:(OI)(CI)F"},
		{"icacls", filepath.Join(dir, "notificateur"), "/grant", "*S-1-5-32-545:(OI)(CI)RX"},
	} {
		if err := run(st[0], st[1:]...); err != nil {
			fmt.Fprintln(os.Stderr, "Avertissement :", err)
		}
	}
	conf := mgr.Config{
		DisplayName:  "MARWA GUARDIAN",
		Description:  "Surveillance et protection des données de POS Marwa : santé de l'ordinateur, arrêts anormaux, base de données, sauvegardes, alertes.",
		StartType:    mgr.StartAutomatic,
		ErrorControl: mgr.ErrorNormal,
	}
	s, err := m.OpenService(serviceName)
	if err == nil {
		// Mise à jour : droits par défaut rétablis (le service protégé ne s'arrête pas sinon), arrêt, nouveau programme
		s.Close()
		_ = platform.UnprotectService(serviceName)
		if s, err = m.OpenService(serviceName); err != nil {
			return err
		}
		stopService(s)
		cur, err := s.Config()
		if err != nil {
			s.Close()
			return err
		}
		cur.BinaryPathName = `"` + exe + `" service`
		cur.DisplayName, cur.Description, cur.StartType, cur.ErrorControl = conf.DisplayName, conf.Description, conf.StartType, conf.ErrorControl
		cur.ServiceStartName, cur.Password = "LocalSystem", ""
		if err := s.UpdateConfig(cur); err != nil {
			s.Close()
			return fmt.Errorf("mise à jour du service : %w", err)
		}
		fmt.Println("Service MarwaGuardian mis à jour.")
	} else {
		s, err = m.CreateService(serviceName, exe, conf, "service")
		if err != nil {
			return fmt.Errorf("création du service : %w", err)
		}
		fmt.Println("Service MarwaGuardian créé.")
	}
	defer s.Close()
	// Toujours relancé : après un plantage comme après un arrêt sur erreur
	_ = s.SetRecoveryActions([]mgr.RecoveryAction{{Type: mgr.ServiceRestart, Delay: 10 * time.Second}, {Type: mgr.ServiceRestart, Delay: 30 * time.Second}, {Type: mgr.ServiceRestart, Delay: time.Minute}}, 86400)
	_ = s.SetRecoveryActionsOnNonCrashFailures(true)
	// Notificateur : version « fenêtre » du programme (aucune fenêtre noire à l'ouverture de session)
	notif := filepath.Join(filepath.Dir(exe), notifierExe)
	if _, err := os.Stat(notif); err != nil {
		notif = exe
	}
	if k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, runKey, registry.SET_VALUE|registry.WOW64_64KEY); err == nil {
		_ = k.SetStringValue(runValue, `"`+notif+`" notificateur`)
		k.Close()
	}
	if pw := os.Getenv("GUARDIAN_MOT_DE_PASSE"); pw != "" {
		if err := setPassword(); err != nil {
			return err
		}
	}
	if err := s.Start(); err != nil {
		return fmt.Errorf("démarrage du service : %w", err)
	}
	// Vérifie qu'il tourne vraiment (sinon l'erreur est affichée au lieu d'un faux « installé »)
	for i := 0; i < 40; i++ {
		st, err := s.Query()
		if err == nil && st.State == svc.Running {
			if ok := waitConsole(20 * time.Second); !ok {
				return fmt.Errorf("le service tourne mais la console ne répond pas : voir %s", filepath.Join(dir, "guardian.log"))
			}
			// Service protégé : ni arrêt ni suppression depuis services.msc (désinstallation : mot de passe du gardien)
			if err := platform.ProtectService(serviceName); err != nil {
				fmt.Fprintln(os.Stderr, "Avertissement : protection du service :", err)
			}
			fmt.Println("MARWA GUARDIAN installé : le service tourne, démarrera avec Windows et est protégé contre l'arrêt.")
			return nil
		}
		if err == nil && st.State == svc.Stopped && i > 4 {
			return fmt.Errorf("le service s'est arrêté au démarrage : voir %s", filepath.Join(dir, "guardian.log"))
		}
		time.Sleep(500 * time.Millisecond)
	}
	return errors.New("le service ne démarre pas (délai dépassé)")
}

// waitConsole : la console répond-elle sur 127.0.0.1 ?
func waitConsole(d time.Duration) bool {
	cfg, _ := core.LoadConfig(platform.DataDir())
	url := fmt.Sprintf("http://127.0.0.1:%d/api/sante", cfg.Port)
	cl := &http.Client{Timeout: 2 * time.Second}
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
		if r, err := cl.Get(url); err == nil {
			r.Body.Close()
			return true
		}
	}
	return false
}

func stopService(s *mgr.Service) {
	if st, err := s.Query(); err != nil || st.State == svc.Stopped {
		return
	}
	_, _ = s.Control(svc.Stop)
	for i := 0; i < 40; i++ {
		if st, err := s.Query(); err != nil || st.State == svc.Stopped {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// serviceState : état du service sans droits administrateur (lecture seule). "" : non installé.
func serviceState() string {
	h, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return ""
	}
	defer windows.CloseServiceHandle(h)
	n, _ := windows.UTF16PtrFromString(serviceName)
	sh, err := windows.OpenService(h, n, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return ""
	}
	defer windows.CloseServiceHandle(sh)
	var st windows.SERVICE_STATUS
	if err := windows.QueryServiceStatus(sh, &st); err != nil {
		return ""
	}
	if st.CurrentState == windows.SERVICE_RUNNING {
		return "running"
	}
	return "stopped"
}

func message(title, text string, flags uint32) int32 {
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(text)
	r, _ := windows.MessageBox(0, m, t, flags|windows.MB_SETFOREGROUND|windows.MB_TOPMOST)
	return r
}

// defaultCommand : double-clic sur MarwaGuardian.exe → accueil (jamais l'agent dans une fenêtre noire).
func defaultCommand() string { return "accueil" }

// accueil : ouvre la console si le service tourne ; sinon explique et propose de le démarrer.
func accueil() error {
	_, _, _ = windows.NewLazySystemDLL("kernel32.dll").NewProc("FreeConsole").Call() // ferme la fenêtre noire du double-clic
	switch serviceState() {
	case "running":
		return openConsole()
	case "stopped":
		if message("MARWA GUARDIAN", "La surveillance MARWA GUARDIAN est arrêtée.\n\nLa redémarrer maintenant ? (Windows demandera l'autorisation administrateur.)", windows.MB_YESNO|windows.MB_ICONWARNING) == 6 {
			exe, _ := os.Executable()
			verb, _ := windows.UTF16PtrFromString("runas")
			file, _ := windows.UTF16PtrFromString(exe)
			args, _ := windows.UTF16PtrFromString("demarrer")
			if err := windows.ShellExecute(0, verb, file, args, nil, windows.SW_HIDE); err != nil {
				return nil // autorisation refusée
			}
			if waitConsole(30 * time.Second) {
				return openConsole()
			}
			message("MARWA GUARDIAN", "Le service ne répond pas. Consultez le journal : "+filepath.Join(platform.DataDir(), "guardian.log"), windows.MB_OK|windows.MB_ICONERROR)
		}
		return nil
	default:
		message("MARWA GUARDIAN", "MARWA GUARDIAN n'est pas encore installé sur cet ordinateur.\n\nLancez « Installer-MARWA-GUARDIAN.exe » : il installe la surveillance permanente (service Windows qui démarre avec l'ordinateur) et crée le raccourci « MARWA GUARDIAN ».", windows.MB_OK|windows.MB_ICONINFORMATION)
		return nil
	}
}

// startService : « demarrer » (administrateur), utilisé par l'accueil.
func startService() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer s.Close()
	return s.Start()
}

// singleInstance : un seul notificateur par session (sinon chaque alerte s'afficherait deux fois).
func singleInstance(name string) bool {
	n, _ := windows.UTF16PtrFromString(`Local\` + name)
	_, err := windows.CreateMutex(nil, false, n)
	return !errors.Is(err, windows.ERROR_ALREADY_EXISTS)
}

func uninstall() error {
	if err := requireGuardianPassword(); err != nil {
		return err
	}
	_ = platform.UnprotectService(serviceName)
	cfg, _ := core.LoadConfig(platform.DataDir())
	posDir := cfg.PosDir
	if posDir == "" {
		posDir = platform.RegString(`SOFTWARE\POSMarwaBureau`, "Dossier")
	}
	defer core.ReleaseLocks(posDir) // POS Marwa redevient désinstallable normalement
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("droits administrateur nécessaires : %w", err)
	}
	defer m.Disconnect()
	if s, err := m.OpenService(serviceName); err == nil {
		stopService(s)
		if err := s.Delete(); err != nil {
			s.Close()
			return err
		}
		s.Close()
	}
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, runKey, registry.SET_VALUE|registry.WOW64_64KEY); err == nil {
		_ = k.DeleteValue(runValue)
		k.Close()
	}
	_ = run("taskkill", "/F", "/IM", notifierExe) // notificateurs des sessions ouvertes
	fmt.Println("MARWA GUARDIAN désinstallé. L'historique est conservé dans", platform.DataDir())
	return nil
}

// ------------------------------------------------------------------------------------------------ console

func openConsole() error {
	cfg, _ := core.LoadConfig(platform.DataDir())
	url := fmt.Sprintf("http://127.0.0.1:%d/", cfg.Port)
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		edge := filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`)
		if _, err := os.Stat(edge); err == nil && base != "" {
			return exec.Command(edge, "--app="+url, "--no-first-run").Start()
		}
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// ------------------------------------------------------------------------------------------------ notifications

// showNotification : notification Windows (centre de notifications) ; cliquer ouvre la console. Le texte passe par une
// variable d'environnement (jamais dans la ligne de commande) et il est échappé pour le XML.
func showNotification(a Alert, console string) error {
	x := html.EscapeString
	scenario := ""
	if a.Severity >= 3 {
		scenario = ` scenario="reminder"` // reste affichée jusqu'à ce qu'on la ferme
	}
	body := a.Problem
	if a.Advice != "" {
		body += " " + a.Advice
	}
	toast := `<toast activationType="protocol" launch="` + x(console+"#incidents") + `"` + scenario + `><visual><binding template="ToastGeneric">` +
		`<text>` + x(a.Label+" — "+a.Title) + `</text><text>` + x(body) + `</text><text placement="attribution">MARWA GUARDIAN</text></binding></visual>` +
		`<actions><action content="Voir les détails" activationType="protocol" arguments="` + x(console+"#incidents") + `"/><action content="Fermer" activationType="system" arguments="dismiss"/></actions></toast>`
	script := `$ErrorActionPreference='Stop';` +
		`[void][Windows.UI.Notifications.ToastNotificationManager,Windows.UI.Notifications,ContentType=WindowsRuntime];` +
		`[void][Windows.Data.Xml.Dom.XmlDocument,Windows.Data.Xml.Dom.XmlDocument,ContentType=WindowsRuntime];` +
		`$x=New-Object Windows.Data.Xml.Dom.XmlDocument;$x.LoadXml($env:GUARDIAN_TOAST);` +
		`$n=[Windows.UI.Notifications.ToastNotification]::new($x);` +
		`[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe').Show($n)`
	c := hiddenCmd("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	c.Env = append(os.Environ(), "GUARDIAN_TOAST="+toast)
	if out, err := c.CombinedOutput(); err != nil {
		// Repli : boîte de message (toujours visible) pour les alertes graves
		if a.Severity >= 3 {
			t, _ := windows.UTF16PtrFromString("MARWA GUARDIAN — " + a.Title)
			m, _ := windows.UTF16PtrFromString(body)
			_, _ = windows.MessageBox(0, m, t, windows.MB_OK|windows.MB_ICONWARNING|windows.MB_SETFOREGROUND)
			return nil
		}
		return fmt.Errorf("notification Windows : %v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
