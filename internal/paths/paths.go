// Package paths resolves the portable directory layout of MARWA SERVER MANAGER.
//
//	MARWA SERVER MANAGER/
//	  MARWA_SERVER_MANAGER.exe
//	  database/server_manager.db
//	  config/ logs/ backups/ certificates/ projects/ modules/ services/ resources/ reports/
package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

// Layout holds every directory used by the application.
type Layout struct {
	Root         string
	Database     string
	Config       string
	Logs         string
	Backups      string
	Certificates string
	Projects     string
	Modules      string
	Services     string
	Resources    string
	Reports      string
}

// EnvHome can override the root directory (useful for development and tests).
const EnvHome = "MARWA_HOME"

// Resolve computes the layout. Priority: explicit override, MARWA_HOME, executable dir.
func Resolve(override string) (*Layout, error) {
	root := override
	if root == "" {
		root = os.Getenv(EnvHome)
	}
	if root == "" {
		exe, err := os.Executable()
		if err != nil {
			return nil, fmt.Errorf("localisation de l'exécutable: %w", err)
		}
		if r, err := filepath.EvalSymlinks(exe); err == nil {
			exe = r
		}
		root = filepath.Dir(exe)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	return New(abs), nil
}

// New builds a layout below root.
func New(root string) *Layout {
	j := func(n string) string { return filepath.Join(root, n) }
	return &Layout{
		Root: root, Database: j("database"), Config: j("config"), Logs: j("logs"),
		Backups: j("backups"), Certificates: j("certificates"), Projects: j("projects"),
		Modules: j("modules"), Services: j("services"), Resources: j("resources"), Reports: j("reports"),
	}
}

// All lists every directory of the layout.
func (l *Layout) All() []string {
	return []string{l.Database, l.Config, l.Logs, l.Backups, l.Certificates, l.Projects,
		l.Modules, l.Services, l.Resources, l.Reports}
}

// Sensitive lists the directories that must be restricted to administrators.
func (l *Layout) Sensitive() []string {
	return []string{l.Database, l.Config, l.Certificates, l.Backups}
}

// Ensure creates all directories.
func (l *Layout) Ensure() error {
	for _, d := range l.All() {
		perm := os.FileMode(0o755)
		for _, s := range l.Sensitive() {
			if s == d {
				perm = 0o700
			}
		}
		if err := os.MkdirAll(d, perm); err != nil {
			return fmt.Errorf("création du dossier %s: %w", d, err)
		}
	}
	return nil
}

// DBPath is the path of the internal SQLite database.
func (l *Layout) DBPath() string { return filepath.Join(l.Database, "server_manager.db") }

// ACMECache is where Let's Encrypt account keys and certificates are stored.
func (l *Layout) ACMECache() string { return filepath.Join(l.Certificates, "acme") }

// CustomCerts is where manually imported certificates are stored.
func (l *Layout) CustomCerts() string { return filepath.Join(l.Certificates, "custom") }
