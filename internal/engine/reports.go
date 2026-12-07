package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/helpmeniger/pos-wan/internal/diag"
	"github.com/helpmeniger/pos-wan/internal/report"
	"github.com/helpmeniger/pos-wan/internal/store"
)

// GenerateReport creates the PDF report of a diagnostic (0 = latest).
func (e *Engine) GenerateReport(ctx context.Context, diagID int64, actor string) (*store.FileRecord, error) {
	var d *store.Diagnostic
	var err error
	if diagID == 0 {
		d, err = e.Store.LatestDiagnostic(ctx, "")
	} else {
		d, err = e.Store.GetDiagnostic(ctx, diagID)
	}
	if err != nil {
		return nil, errors.New("aucun diagnostic disponible : lancez d'abord un diagnostic")
	}
	var snap diag.Snapshot
	json.Unmarshal([]byte(d.Data), &snap)
	ops, _ := e.Store.ListOperations(ctx, 200)
	doms, _ := e.Store.ListDomains(ctx)
	cs, _ := e.Store.ListCerts(ctx)
	path := e.reportPath(d.ID)
	err = report.Generate(path, &report.Input{Diagnostic: d, Snapshot: &snap, Operations: ops, Domains: doms, Certs: cs, Version: Version})
	if err != nil {
		e.op(ctx, actor, "rapports", "Génération du rapport PDF", fmt.Sprint(d.ID), err, "", nil)
		return nil, err
	}
	id, err := e.Store.AddReport(ctx, path, d.ID, fileSize(path))
	e.op(ctx, actor, "rapports", "Génération du rapport PDF", path, err, "", nil)
	if err != nil {
		return nil, err
	}
	return e.Store.GetReport(ctx, id)
}

// CreateBackup creates a manual backup.
func (e *Engine) CreateBackup(ctx context.Context, note, actor string) (*store.FileRecord, error) {
	rec, man, err := e.Backup.Create(ctx, "manuelle", note)
	details := ""
	if man != nil && len(man.Errors) > 0 {
		details = fmt.Sprint(man.Errors)
	}
	target := ""
	if rec != nil {
		target = rec.Path
	}
	e.op(ctx, actor, "sauvegardes", "Sauvegarde manuelle", target, err, details, nil)
	return rec, err
}

// RestoreBackup restores the selected parts of a backup ("database", "firewall").
func (e *Engine) RestoreBackup(ctx context.Context, id int64, parts []string, actor string) error {
	rec, err := e.Store.GetBackup(ctx, id)
	if err != nil {
		return err
	}
	e.opMu.Lock()
	defer e.opMu.Unlock()
	var errs []error
	for _, p := range parts {
		switch p {
		case "database":
			err := e.Backup.RestoreDatabase(ctx, rec)
			if err == nil {
				e.ReloadRoutes(ctx)
			}
			e.op(ctx, actor, "sauvegardes", "Restauration de la base interne", rec.Path, err, "", nil)
			errs = append(errs, err)
		case "firewall":
			if !IsWindows() {
				errs = append(errs, ErrNotWindows)
				continue
			}
			if _, _, err := e.Backup.Create(ctx, "avant-restauration", "pare-feu avant restauration"); err != nil {
				errs = append(errs, err)
				continue
			}
			err := e.Backup.RestoreFirewall(ctx, rec)
			e.op(ctx, actor, "sauvegardes", "Restauration du pare-feu", rec.Path, err, "", nil)
			errs = append(errs, err)
		default:
			errs = append(errs, fmt.Errorf("élément inconnu %q", p))
		}
	}
	return errors.Join(errs...)
}
