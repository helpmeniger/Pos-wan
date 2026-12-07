// Package backup creates and restores backups: internal database, Windows firewall policy,
// network configuration and settings. A backup is taken before every sensitive operation.
package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/helpmeniger/pos-wan/internal/firewall"
	"github.com/helpmeniger/pos-wan/internal/logx"
	"github.com/helpmeniger/pos-wan/internal/netinfo"
	"github.com/helpmeniger/pos-wan/internal/store"
	"github.com/helpmeniger/pos-wan/internal/sysinfo"
)

// Manifest describes the content of a backup.
type Manifest struct {
	CreatedAt time.Time         `json:"created_at"`
	Kind      string            `json:"kind"`
	Note      string            `json:"note"`
	Files     map[string]string `json:"files"`
	Errors    []string          `json:"errors,omitempty"`
	Schema    int               `json:"schema"`
	Host      string            `json:"host"`
}

// Manager handles backups.
type Manager struct {
	Dir      string
	Store    *store.Store
	Firewall *firewall.Manager
	Net      *netinfo.Collector
	Sys      *sysinfo.Collector
	Log      *logx.Logger
	// RestorePoint enables a System Restore point before network changes (Windows client editions).
	RestorePoint bool
}

// Create writes a new backup and records it.
func (m *Manager) Create(ctx context.Context, kind, note string) (*store.FileRecord, *Manifest, error) {
	ts := time.Now().Format("20060102-150405")
	dir := filepath.Join(m.Dir, ts+"-"+sanitize(kind))
	for i := 2; exists(dir); i++ {
		dir = filepath.Join(m.Dir, fmt.Sprintf("%s-%s-%d", ts, sanitize(kind), i))
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, nil, err
	}
	h, _ := os.Hostname()
	man := &Manifest{CreatedAt: time.Now(), Kind: kind, Note: note, Files: map[string]string{}, Host: h}
	man.Schema, _ = m.Store.SchemaVersion(ctx)
	if err := m.Store.BackupTo(ctx, filepath.Join(dir, "server_manager.db")); err != nil {
		os.RemoveAll(dir)
		return nil, nil, fmt.Errorf("sauvegarde de la base impossible: %w", err)
	}
	man.Files["database"] = "server_manager.db"
	if settings, err := m.Store.AllSettings(ctx); err == nil {
		b, _ := json.MarshalIndent(settings, "", "  ")
		os.WriteFile(filepath.Join(dir, "settings.json"), b, 0o600)
		man.Files["settings"] = "settings.json"
	}
	if runtime.GOOS == "windows" {
		if m.Firewall != nil {
			if err := m.Firewall.Export(ctx, filepath.Join(dir, "firewall.wfw")); err != nil {
				man.Errors = append(man.Errors, "pare-feu: "+err.Error())
			} else {
				man.Files["firewall"] = "firewall.wfw"
			}
		}
		if m.Net != nil {
			if dump, err := m.Net.ExportConfig(ctx); err == nil {
				os.WriteFile(filepath.Join(dir, "network-netsh.txt"), dump, 0o600)
				man.Files["network_netsh"] = "network-netsh.txt"
			} else {
				man.Errors = append(man.Errors, "réseau (netsh): "+err.Error())
			}
			if ni, err := m.Net.Collect(ctx); err == nil {
				b, _ := json.MarshalIndent(ni, "", "  ")
				os.WriteFile(filepath.Join(dir, "network.json"), b, 0o600)
				man.Files["network"] = "network.json"
			}
		}
		if m.RestorePoint && m.Sys != nil && (kind == "avant-reseau") {
			if err := m.Sys.CreateRestorePoint(ctx, "MARWA SERVER MANAGER - "+note); err != nil {
				man.Errors = append(man.Errors, "point de restauration: "+err.Error())
			} else {
				man.Files["restore_point"] = "point de restauration Windows créé"
			}
		}
	}
	b, _ := json.MarshalIndent(man, "", "  ")
	os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0o600)
	size := dirSize(dir)
	id, err := m.Store.AddBackup(ctx, dir, kind, note, size)
	if err != nil {
		return nil, man, err
	}
	if m.Log != nil {
		m.Log.Info("sauvegarde", "Sauvegarde créée", "dossier", dir, "type", kind, "avertissements", strings.Join(man.Errors, "; "))
	}
	return &store.FileRecord{ID: id, TS: man.CreatedAt, Path: dir, Kind: kind, Size: size, Note: note}, man, nil
}

// ReadManifest loads the manifest of a backup.
func ReadManifest(dir string) (*Manifest, error) {
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var m Manifest
	return &m, json.Unmarshal(b, &m)
}

// RestoreDatabase restores the internal database from a backup (a safety backup is made first).
func (m *Manager) RestoreDatabase(ctx context.Context, rec *store.FileRecord) error {
	src := filepath.Join(rec.Path, "server_manager.db")
	if !exists(src) {
		return fmt.Errorf("cette sauvegarde ne contient pas de base de données")
	}
	safety := filepath.Join(m.Dir, time.Now().Format("20060102-150405")+"-avant-restauration", "server_manager.db")
	if err := m.Store.RestoreFrom(ctx, src, safety); err != nil {
		return err
	}
	m.Store.AddBackup(ctx, filepath.Dir(safety), "avant-restauration", "copie automatique avant restauration", dirSize(filepath.Dir(safety)))
	return nil
}

// RestoreFirewall re-imports the complete firewall policy saved in the backup.
func (m *Manager) RestoreFirewall(ctx context.Context, rec *store.FileRecord) error {
	p := filepath.Join(rec.Path, "firewall.wfw")
	if !exists(p) {
		return fmt.Errorf("cette sauvegarde ne contient pas de configuration de pare-feu")
	}
	return m.Firewall.Import(ctx, p)
}

// Prune deletes automatic backups older than days (manual backups are kept).
func (m *Manager) Prune(ctx context.Context, days int) int {
	list, err := m.Store.ListBackups(ctx)
	if err != nil {
		return 0
	}
	limit := time.Now().AddDate(0, 0, -days)
	n := 0
	for _, b := range list {
		if b.Kind == "manuelle" || b.TS.After(limit) {
			continue
		}
		if strings.HasPrefix(filepath.Clean(b.Path), filepath.Clean(m.Dir)) {
			os.RemoveAll(b.Path)
		}
		m.Store.DeleteBackupRecord(ctx, b.ID)
		n++
	}
	return n
}

func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			return r
		}
		return '-'
	}, strings.ToLower(s))
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func dirSize(dir string) int64 {
	var n int64
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if i, e := d.Info(); e == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}
