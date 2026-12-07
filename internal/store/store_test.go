package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigrationsBackupRestore(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "database", "server_manager.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	v, _ := s.SchemaVersion(ctx)
	if v != LatestVersion() || v < 1 {
		t.Fatalf("schéma %d, attendu %d", v, LatestVersion())
	}
	if r, err := s.Integrity(ctx); err != nil || r != "ok" {
		t.Fatalf("intégrité : %s %v", r, err)
	}
	s.SetSetting(ctx, "acme.email", "avant@example.com")
	a := &Application{Name: "POS MARWA", LocalURL: "http://127.0.0.1/pos-marwa/public", LocalPort: 80}
	if err := s.SaveApp(ctx, a); err != nil || a.ID == 0 {
		t.Fatal(err)
	}
	bk := filepath.Join(dir, "backups", "b1.db")
	if err := s.BackupTo(ctx, bk); err != nil {
		t.Fatal(err)
	}
	s.SetSetting(ctx, "acme.email", "apres@example.com")
	s.DeleteApp(ctx, a.ID)
	if err := s.RestoreFrom(ctx, bk, filepath.Join(dir, "backups", "securite.db")); err != nil {
		t.Fatal(err)
	}
	if got := s.GetSetting(ctx, "acme.email", ""); got != "avant@example.com" {
		t.Fatalf("restauration : %q", got)
	}
	if _, err := s.GetApp(ctx, a.ID); err != nil {
		t.Fatalf("application non restaurée : %v", err)
	}
	// reopening is idempotent (migrations not re-applied)
	s.Close()
	s2, err := Open(filepath.Join(dir, "database", "server_manager.db"))
	if err != nil {
		t.Fatal(err)
	}
	s2.Close()
	// invalid backup refused
	s3, _ := Open(filepath.Join(dir, "database", "server_manager.db"))
	defer s3.Close()
	if err := s3.RestoreFrom(ctx, filepath.Join(dir, "inexistant.db"), ""); err == nil {
		t.Fatal("sauvegarde inexistante acceptée")
	}
}

func TestIPHistory(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if ch, _, _ := s.RecordIP(ctx, "203.0.113.1", ""); ch {
		t.Fatal("première adresse comptée comme un changement")
	}
	if ch, _, _ := s.RecordIP(ctx, "203.0.113.1", ""); ch {
		t.Fatal("adresse identique comptée comme un changement")
	}
	ch, prev, _ := s.RecordIP(ctx, "203.0.113.2", "")
	if !ch || prev.IPv4 != "203.0.113.1" {
		t.Fatalf("changement non détecté : %v %+v", ch, prev)
	}
}
