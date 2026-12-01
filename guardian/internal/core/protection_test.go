package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProtectionPos(t *testing.T) {
	a, s := testAgent(t)
	usb := t.TempDir()
	fixtures(t, map[string]string{"volumes.json": `[{"root": "` + usb + `", "label": "CLE-X", "removable": true}]`})
	pos, _ := bureau(t, a)
	w := func(rel, c string) {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(pos, rel)), 0o755)
		_ = os.WriteFile(filepath.Join(pos, rel), []byte(c), 0o644)
	}
	w("app/config/app.php", "<?php return ['version' => '3.17.1'];")
	w("app/app/Core/DB.php", "<?php // base")
	w("php/php.exe", "binaire")
	w("app/storage/logs/app.log", "journal")         // exclu
	w("app/addons/fiscal/pont-secef/jeton.txt", "x") // exclu
	w("Desinstaller", "désinstallateur")
	a.CheckProtection()
	st := a.Status().Protection
	if !st.Applicable || !st.Locked || st.Files != 3 || st.Version != "3.17.1" {
		t.Fatalf("référence et verrou attendus (3 fichiers : config, DB.php, php.exe ; les .exe de la racine comptent sous Windows) : %+v", st)
	}
	if fi, _ := os.Stat(filepath.Join(pos, "Desinstaller")); fi.Mode().Perm() != 0 {
		t.Fatalf("désinstallateur verrouillé : %v", fi.Mode())
	}
	// Données qui changent : jamais d'alerte
	w("app/storage/logs/app.log", "journal plus long")
	a.CheckProtection()
	if len(open(s, "fichiers_pos_modifies")) != 0 {
		t.Fatal("journal modifié : pas d'alerte")
	}
	// Fichier du logiciel modifié hors mise à jour → alerte, qui reste jusqu'à acceptation
	w("app/app/Core/DB.php", "<?php // modifié par quelqu'un")
	a.CheckProtection()
	a.CheckProtection()
	inc := open(s, "fichiers_pos_modifies")
	if len(inc) != 1 || !strings.Contains(inc[0].Details["Fichiers"], "app/app/Core/DB.php") {
		t.Fatalf("modification signalée : %+v", inc)
	}
	if err := a.AcceptFiles(); err != nil || len(open(s, "fichiers_pos_modifies")) != 0 {
		t.Fatalf("état accepté : %v", err)
	}
	// Mise à jour de POS Marwa : reconnue, aucune alerte
	w("app/config/app.php", "<?php return ['version' => '3.18.0'];")
	w("app/app/Core/Nouveau.php", "<?php")
	a.CheckProtection()
	if len(open(s, "fichiers_pos_modifies")) != 0 || a.Status().Protection.Version != "3.18.0" {
		t.Fatalf("mise à jour reconnue : %+v", a.Status().Protection)
	}
	// Désinstallation autorisée temporairement, puis reverrouillée à l'échéance
	until, err := a.UnlockUninstall(15 * time.Minute)
	if err != nil || until.Sub(a.Now()) != 15*time.Minute {
		t.Fatalf("autorisation : %v", err)
	}
	a.CheckProtection()
	if fi, _ := os.Stat(filepath.Join(pos, "Desinstaller")); fi.Mode().Perm() == 0 || a.Status().Protection.Locked {
		t.Fatal("pendant l'autorisation : désinstallateur accessible")
	}
	later := a.Now().Add(16 * time.Minute)
	a.Now = func() time.Time { return later }
	a.CheckProtection()
	if fi, _ := os.Stat(filepath.Join(pos, "Desinstaller")); fi.Mode().Perm() != 0 {
		t.Fatal("échéance passée : désinstallateur reverrouillé")
	}
	// Copie du logiciel sur la clé USB → alerte critique ; les sauvegardes de Guardian n'en déclenchent pas
	_ = os.MkdirAll(filepath.Join(usb, "MARWA GUARDIAN", "pc", "app", "config"), 0o755)
	_ = os.WriteFile(filepath.Join(usb, "MARWA GUARDIAN", "pc", "pos-marwa.ini"), []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(usb, "MARWA GUARDIAN", "pc", "app", "config", "app.php"), []byte("x"), 0o644)
	a.CheckProtection()
	if len(open(s, "copie_pos_detectee")) != 0 {
		t.Fatal("dossier de sauvegarde de Guardian : pas d'alerte")
	}
	_ = os.MkdirAll(filepath.Join(usb, "Mes fichiers", "POS Marwa", "app", "config"), 0o755)
	_ = os.WriteFile(filepath.Join(usb, "Mes fichiers", "POS Marwa", "pos-marwa.ini"), []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(usb, "Mes fichiers", "POS Marwa", "app", "config", "app.php"), []byte("x"), 0o644)
	a.CheckProtection()
	if c := open(s, "copie_pos_detectee"); len(c) != 1 || !strings.Contains(c[0].Problem, "POS Marwa") {
		t.Fatalf("copie détectée : %+v", c)
	}
	// Désinstallation de Guardian : POS Marwa redevient désinstallable
	ReleaseLocks(pos)
	if fi, _ := os.Stat(filepath.Join(pos, "Desinstaller")); fi.Mode().Perm() == 0 {
		t.Fatal("verrou levé à la désinstallation de Guardian")
	}
}
