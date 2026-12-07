//go:build windows

package service

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/eventlog"
	"golang.org/x/sys/windows/svc/mgr"
)

// IsService reports whether the process was started by the service control manager.
func IsService() bool {
	ok, err := svc.IsWindowsService()
	return err == nil && ok
}

type handler struct{ run Handler }

func (h *handler) Execute(_ []string, req <-chan svc.ChangeRequest, st chan<- svc.Status) (bool, uint32) {
	st <- svc.Status{State: svc.StartPending}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- h.run(ctx) }()
	st <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for {
		select {
		case err := <-done:
			cancel()
			if err != nil {
				if el, e := eventlog.Open(Name); e == nil {
					el.Error(1, "Arrêt sur erreur : "+err.Error())
					el.Close()
				}
				return true, 1
			}
			return false, 0
		case c := <-req:
			switch c.Cmd {
			case svc.Interrogate:
				st <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				st <- svc.Status{State: svc.StopPending}
				cancel()
				select {
				case <-done:
				case <-time.After(20 * time.Second):
				}
				return false, 0
			}
		}
	}
}

// Run runs h under the service control manager.
func Run(h Handler) error {
	if el, err := eventlog.Open(Name); err == nil {
		el.Info(1, "Démarrage du service "+DisplayName)
		el.Close()
	}
	return svc.Run(Name, &handler{run: h})
}

// Install registers the service (automatic start, LocalSystem, restart on failure).
func Install(exe string, args ...string) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("gestionnaire de services : %w (droits administrateur requis)", err)
	}
	defer m.Disconnect()
	if s, err := m.OpenService(Name); err == nil {
		// upgrade: update the binary path
		defer s.Close()
		cfg, err := s.Config()
		if err != nil {
			return err
		}
		cfg.BinaryPathName = quoteArgs(exe, args)
		cfg.StartType = mgr.StartAutomatic
		cfg.DelayedAutoStart = true
		return s.UpdateConfig(cfg)
	}
	s, err := m.CreateService(Name, exe, mgr.Config{
		DisplayName: DisplayName, Description: Description, StartType: mgr.StartAutomatic, DelayedAutoStart: true,
	}, args...)
	if err != nil {
		return err
	}
	defer s.Close()
	_ = s.SetRecoveryActions([]mgr.RecoveryAction{
		{Type: mgr.ServiceRestart, Delay: 10 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 30 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 2 * time.Minute},
	}, 86400)
	if err := eventlog.InstallAsEventCreate(Name, eventlog.Error|eventlog.Warning|eventlog.Info); err != nil && !strings.Contains(err.Error(), "exists") {
		// non fatal
		_ = err
	}
	return nil
}

func quoteArgs(exe string, args []string) string {
	s := `"` + exe + `"`
	for _, a := range args {
		if strings.ContainsAny(a, " \t") {
			a = `"` + a + `"`
		}
		s += " " + a
	}
	return s
}

// Uninstall stops and removes the service. Data are kept.
func Uninstall() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(Name)
	if err != nil {
		return fmt.Errorf("service non installé")
	}
	defer s.Close()
	_ = stopService(s)
	if err := s.Delete(); err != nil {
		return err
	}
	_ = eventlog.Remove(Name)
	return nil
}

// Start starts the service.
func Start() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(Name)
	if err != nil {
		return fmt.Errorf("service non installé")
	}
	defer s.Close()
	if err := s.Start(); err != nil {
		return err
	}
	for i := 0; i < 30; i++ {
		q, err := s.Query()
		if err == nil && q.State == svc.Running {
			return nil
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("le service n'a pas démarré dans le délai imparti (voir journaux)")
}

func stopService(s *mgr.Service) error {
	q, err := s.Control(svc.Stop)
	if err != nil {
		return err
	}
	for i := 0; i < 30 && q.State != svc.Stopped; i++ {
		time.Sleep(time.Second)
		if q, err = s.Query(); err != nil {
			return err
		}
	}
	return nil
}

// Stop stops the service.
func Stop() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService(Name)
	if err != nil {
		return fmt.Errorf("service non installé")
	}
	defer s.Close()
	return stopService(s)
}

// Status returns "running", "stopped", "not_installed" or another state.
func Status() string {
	m, err := mgr.Connect()
	if err != nil {
		// non-admin users can still query with limited access
		return statusLimited()
	}
	defer m.Disconnect()
	s, err := m.OpenService(Name)
	if err != nil {
		return "not_installed"
	}
	defer s.Close()
	return stateName(s)
}

func statusLimited() string {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return "unknown"
	}
	defer windows.CloseServiceHandle(scm)
	n, _ := windows.UTF16PtrFromString(Name)
	h, err := windows.OpenService(scm, n, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return "not_installed"
	}
	s := &mgr.Service{Name: Name, Handle: h}
	defer s.Close()
	return stateName(s)
}

func stateName(s *mgr.Service) string {
	q, err := s.Query()
	if err != nil {
		return "unknown"
	}
	switch q.State {
	case svc.Running:
		return "running"
	case svc.Stopped:
		return "stopped"
	case svc.StartPending:
		return "starting"
	case svc.StopPending:
		return "stopping"
	}
	return "unknown"
}

// IsAdmin reports whether the process runs elevated.
func IsAdmin() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

// Elevate restarts the current executable with administrator rights (UAC prompt).
func Elevate(args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	params, _ := windows.UTF16PtrFromString(strings.Join(args, " "))
	return windows.ShellExecute(0, verb, file, params, nil, windows.SW_SHOWNORMAL)
}

// OpenURL opens url in the default browser.
func OpenURL(url string) error {
	verb, _ := windows.UTF16PtrFromString("open")
	u, _ := windows.UTF16PtrFromString(url)
	return windows.ShellExecute(0, verb, u, nil, nil, windows.SW_SHOWNORMAL)
}

