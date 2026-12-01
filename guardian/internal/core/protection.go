package core

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"marwa/guardian/internal/platform"
	"marwa/guardian/internal/store"
)

// Protection de POS Marwa (édition Bureau) :
//   - désinstallation verrouillée : le désinstallateur de POS Marwa n'est accessible qu'au compte SYSTEM ; il est rendu
//     pour 15 minutes avec le mot de passe du gardien (console) ;
//   - fichiers du logiciel surveillés (programme, PHP, MariaDB) : modification, ajout ou suppression hors mise à jour
//     → alerte ; une mise à jour de POS Marwa (nouvelle version) est reconnue et acceptée ;
//   - copie du logiciel détectée sur une clé USB ou un disque externe → alerte critique.
// Limites (dites dans la console) : un administrateur Windows peut toujours reprendre la main ; la lecture des fichiers
// par le compte qui fait tourner POS Marwa ne peut pas être interdite (le logiciel en a besoin pour fonctionner).

// ProtectionStatus : état affiché par la console.
type ProtectionStatus struct {
	Active        bool       `json:"active"`
	Applicable    bool       `json:"applicable"` // POS Marwa Bureau trouvé
	Uninstaller   string     `json:"uninstaller"`
	Locked        bool       `json:"locked"`
	UnlockedUntil *time.Time `json:"unlocked_until"`
	Files         int        `json:"files"`   // fichiers surveillés
	Version       string     `json:"version"` // version de POS Marwa de la référence
	Checked       *time.Time `json:"checked"`
	Changes       []string   `json:"changes"` // dernières différences relevées (au plus 15)
	Note          string     `json:"note"`
}

type fileRef struct {
	Size  int64  `json:"s"`
	MTime int64  `json:"m"`
	Hash  string `json:"h"`
}

type baseline struct {
	Version string             `json:"version"`
	Files   map[string]fileRef `json:"files"`
	At      time.Time          `json:"at"`
}

var protMu sync.Mutex

var reVersion = regexp.MustCompile(`'version'\s*=>\s*'([^']+)'`)

// posVersion : version de POS Marwa installée (app/config/app.php).
func posVersion(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "app", "config", "app.php"))
	if err != nil {
		return ""
	}
	if m := reVersion.FindSubmatch(b); m != nil {
		return string(m[1])
	}
	return ""
}

// uninstallerPath : désinstallateur de POS Marwa Bureau (registre, sinon emplacement par défaut).
func uninstallerPath(dir string) string {
	u := strings.Trim(platform.RegString(`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\POSMarwaBureau`, "UninstallString"), `" `)
	if u == "" {
		u = filepath.Join(dir, platform.ExeName("Desinstaller"))
	}
	return u
}

// excluded : données et parties qui changent normalement (jamais surveillées).
func excluded(rel string) bool {
	r := filepath.ToSlash(rel)
	for _, p := range []string{"app/storage/", "app/public/uploads/", "app/addons/", "donnees/", "app/.env"} {
		if strings.HasPrefix(r, p) || r == strings.TrimSuffix(p, "/") {
			return true
		}
	}
	return strings.HasSuffix(r, ".log") || strings.Contains(r, "/node_modules/.cache/")
}

// scanProgram : empreintes des fichiers du logiciel ; un fichier inchangé (taille et date) garde son empreinte.
func scanProgram(dir string, prev map[string]fileRef) (map[string]fileRef, error) {
	out := map[string]fileRef{}
	roots := []string{"app", "php", filepath.Join("mariadb", "bin"), "node"}
	for _, r := range roots {
		base := filepath.Join(dir, r)
		if _, err := os.Stat(base); err != nil {
			continue
		}
		err := filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // fichier illisible : ignoré (jamais d'arrêt de la surveillance)
			}
			rel, _ := filepath.Rel(dir, p)
			if d.IsDir() {
				if excluded(rel + "/") {
					return filepath.SkipDir
				}
				return nil
			}
			if excluded(rel) || !d.Type().IsRegular() {
				return nil
			}
			fi, err := d.Info()
			if err != nil {
				return nil
			}
			key := filepath.ToSlash(rel)
			ref := fileRef{Size: fi.Size(), MTime: fi.ModTime().Unix()}
			if old, ok := prev[key]; ok && old.Size == ref.Size && old.MTime == ref.MTime {
				ref.Hash = old.Hash
			} else if h, err := fileSHA(p); err == nil {
				ref.Hash = h
			}
			out[key] = ref
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	// Programmes à la racine (POS Marwa.exe, désinstallateur…)
	if m, _ := filepath.Glob(filepath.Join(dir, "*.exe")); m != nil {
		for _, p := range m {
			if fi, err := os.Stat(p); err == nil {
				key := filepath.Base(p)
				ref := fileRef{Size: fi.Size(), MTime: fi.ModTime().Unix()}
				if old, ok := prev[key]; ok && old.Size == ref.Size && old.MTime == ref.MTime {
					ref.Hash = old.Hash
				} else if h, err := fileSHA(p); err == nil {
					ref.Hash = h
				}
				out[key] = ref
			}
		}
	}
	return out, nil
}

func diffFiles(old, cur map[string]fileRef) (added, removed, changed []string) {
	for k, v := range cur {
		if o, ok := old[k]; !ok {
			added = append(added, k)
		} else if o.Hash != v.Hash {
			changed = append(changed, k)
		}
	}
	for k := range old {
		if _, ok := cur[k]; !ok {
			removed = append(removed, k)
		}
	}
	sort.Strings(added)
	sort.Strings(removed)
	sort.Strings(changed)
	return
}

func (a *Agent) loadBaseline() *baseline {
	raw := a.S.Get1("protection:reference")
	if raw == "" {
		return nil
	}
	var b baseline
	if json.Unmarshal([]byte(raw), &b) != nil {
		return nil
	}
	return &b
}

func (a *Agent) saveBaseline(b baseline) {
	if raw, err := json.Marshal(b); err == nil {
		_ = a.S.Set("protection:reference", string(raw))
	}
}

func (a *Agent) unlockedUntil() *time.Time {
	if t, err := time.Parse(time.RFC3339, a.S.Get1("protection:deverrouille_jusqua")); err == nil && a.Now().Before(t) {
		return &t
	}
	return nil
}

// CheckProtection : verrou de la désinstallation, fichiers du logiciel, copies sur supports amovibles.
func (a *Agent) CheckProtection() {
	protMu.Lock() // une vérification à la fois (les autres attendent leur tour, aucune n'est perdue)
	defer protMu.Unlock()
	cfg := a.cfg()
	p := a.Status().Pos
	if p.Kind == "" {
		p = a.posInfo()
	}
	st := ProtectionStatus{Active: cfg.ProtectPos, Applicable: p.Kind == "bureau" && p.Dir != ""}
	defer func() { a.set(func(s *Status) { s.Protection = st }) }()
	if !st.Applicable {
		st.Note = "POS Marwa Bureau n'a pas été trouvé sur cet ordinateur : rien à protéger ici."
		return
	}
	now := a.Now()
	st.Uninstaller = uninstallerPath(p.Dir)
	st.UnlockedUntil = a.unlockedUntil()
	// 1. Désinstallation verrouillée (sauf autorisation temporaire)
	_, err := os.Stat(st.Uninstaller)
	switch {
	case err != nil:
		st.Note = "Désinstallateur de POS Marwa introuvable (" + st.Uninstaller + ")."
	case cfg.ProtectPos && st.UnlockedUntil == nil:
		if a.S.Get1("protection:verrouille") != st.Uninstaller {
			if err := platform.LockFile(st.Uninstaller); err != nil {
				a.fail("protection", fmt.Errorf("verrouillage du désinstallateur : %v", err))
			} else {
				_ = a.S.Set("protection:verrouille", st.Uninstaller)
				_ = a.S.AddJournal("désinstallation de POS Marwa verrouillée", "agent", st.Uninstaller, now)
			}
		}
		st.Locked = a.S.Get1("protection:verrouille") == st.Uninstaller
	default:
		if a.S.Get1("protection:verrouille") != "" {
			if err := platform.UnlockFile(st.Uninstaller); err == nil {
				_ = a.S.Set("protection:verrouille", "")
			}
		}
	}
	if !cfg.ProtectPos {
		return
	}
	// 2. Fichiers du logiciel
	b := a.loadBaseline()
	var prev map[string]fileRef
	if b != nil {
		prev = b.Files
	}
	cur, err := scanProgram(p.Dir, prev)
	if err != nil {
		a.fail("protection", fmt.Errorf("lecture des fichiers de POS Marwa : %v", err))
		return
	}
	a.ok("protection")
	ver := posVersion(p.Dir)
	t := now
	st.Checked, st.Files, st.Version = &t, len(cur), ver
	switch {
	case b == nil:
		a.saveBaseline(baseline{Version: ver, Files: cur, At: now})
		_ = a.S.AddJournal("référence des fichiers de POS Marwa", "agent", fmt.Sprintf("%d fichiers, version %s", len(cur), ver), now)
	case ver != "" && ver != b.Version:
		// Mise à jour de POS Marwa : nouvelle référence, rien de suspect
		a.saveBaseline(baseline{Version: ver, Files: cur, At: now})
		a.clear("fichiers_pos_modifies", "", "mise à jour de POS Marwa "+ver)
		_ = a.S.AddJournal("mise à jour de POS Marwa reconnue", "agent", b.Version+" → "+ver, now)
	default:
		added, removed, changed := diffFiles(b.Files, cur)
		if len(added)+len(removed)+len(changed) == 0 {
			a.saveBaseline(baseline{Version: b.Version, Files: cur, At: b.At}) // mêmes empreintes, dates à jour
			a.clear("fichiers_pos_modifies", "", "fichiers conformes")
			break
		}
		var lines []string
		for _, x := range [][2]any{{"modifié", changed}, {"supprimé", removed}, {"ajouté", added}} {
			for _, f := range x[1].([]string) {
				if len(lines) < 15 {
					lines = append(lines, x[0].(string)+" : "+f)
				}
			}
		}
		st.Changes = lines
		sev := store.Warning
		if len(removed) > 0 || len(changed) > 5 {
			sev = store.Critical
		}
		a.raise(store.Incident{Code: "fichiers_pos_modifies", Severity: sev, Title: "Fichiers du logiciel POS Marwa modifiés",
			Problem: fmt.Sprintf("Depuis la référence (version %s), %d fichier(s) modifié(s), %d supprimé(s), %d ajouté(s), sans mise à jour de POS Marwa.",
				b.Version, len(changed), len(removed), len(added)),
			Consequences: "Une modification du logiciel en dehors d'une mise à jour peut être une tentative de piratage, un virus, ou une erreur de manipulation ; POS Marwa peut mal fonctionner.",
			Recommendations: []string{"Si personne n'a touché au logiciel : ne faites pas de vente importante, faites une sauvegarde et contactez l'assistance de POS Marwa.",
				"Si c'est une intervention connue (technicien) : « Accepter l'état actuel » dans MARWA GUARDIAN → Protection (mot de passe du gardien).",
				"En cas de doute : réinstallez POS Marwa avec l'installateur officiel (vos données sont conservées)."},
			Details: map[string]string{"Fichiers": strings.Join(lines, " ; ")}, Confidence: "certain (empreintes SHA-256)"})
		a.saveBaselineDiff(lines) // la référence reste celle acceptée : l'alerte demeure jusqu'à « Accepter »
	}
	// 3. Copie du logiciel sur un support amovible
	a.checkRemovableCopies(p.Dir)
}

// saveBaselineDiff : différences gardées pour l'affichage.
func (a *Agent) saveBaselineDiff(lines []string) {
	if raw, err := json.Marshal(lines); err == nil {
		_ = a.S.Set("protection:differences", string(raw))
	}
}

// checkRemovableCopies : un dossier contenant POS Marwa (pos-marwa.ini + app/config/app.php) sur une clé USB ou un
// disque externe, hors du dossier « MARWA GUARDIAN » (sauvegardes) → alerte critique.
func (a *Agent) checkRemovableCopies(posDir string) {
	for _, v := range platform.Volumes() {
		if !v.Removable || v.Root == "" {
			continue
		}
		found := ""
		_ = filepath.WalkDir(v.Root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || found != "" {
				return filepath.SkipDir
			}
			rel, _ := filepath.Rel(v.Root, p)
			depth := strings.Count(filepath.ToSlash(rel), "/")
			if d.IsDir() {
				n := strings.ToLower(d.Name())
				if rel != "." && (n == "marwa guardian" || n == "system volume information" || n == "$recycle.bin" || depth >= 3) {
					return filepath.SkipDir
				}
				if _, e1 := os.Stat(filepath.Join(p, "app", "config", "app.php")); e1 == nil {
					if _, e2 := os.Stat(filepath.Join(p, "pos-marwa.ini")); e2 == nil {
						found = p
						return filepath.SkipDir
					}
				}
			}
			return nil
		})
		key := v.Label
		if found == "" {
			a.clear("copie_pos_detectee", key, "aucune copie sur le support")
			continue
		}
		a.raise(store.Incident{Code: "copie_pos_detectee", Key: key, Severity: store.Critical, Title: "Copie du logiciel POS Marwa sur « " + v.Label + " »",
			Problem:      "Le dossier « " + found + " » contient une copie complète du logiciel POS Marwa (programme et configuration).",
			Consequences: "Le logiciel et sa configuration peuvent être emportés hors de la boutique. La copie ne fonctionne pas sur un autre PC sans licence, mais la configuration peut contenir des informations sensibles.",
			Recommendations: []string{"Demandez qui a branché ce support et pourquoi ; supprimez la copie si elle n'est pas autorisée.",
				"Réservez le compte administrateur de Windows au propriétaire ; les caissiers doivent utiliser un compte Windows standard.",
				"Les sauvegardes faites par MARWA GUARDIAN (dossier « MARWA GUARDIAN ») ne déclenchent pas cette alerte."},
			Details: map[string]string{"Support": v.Label, "Dossier": found}, Confidence: "certain (fichiers de POS Marwa trouvés)"})
	}
}

// UnlockUninstall : autorisation temporaire de désinstaller POS Marwa (mot de passe déjà vérifié par l'API).
func (a *Agent) UnlockUninstall(d time.Duration) (time.Time, error) {
	p := a.Status().Pos
	if p.Kind != "bureau" {
		return time.Time{}, fmt.Errorf("POS Marwa Bureau n'est pas installé sur cet ordinateur")
	}
	u := uninstallerPath(p.Dir)
	if err := platform.UnlockFile(u); err != nil {
		return time.Time{}, err
	}
	until := a.Now().Add(d)
	_ = a.S.Set("protection:deverrouille_jusqua", until.Format(time.RFC3339))
	_ = a.S.Set("protection:verrouille", "")
	_ = a.S.AddJournal("désinstallation de POS Marwa autorisée", "administrateur", "jusqu'à "+until.Format("15:04"), a.Now())
	go a.CheckProtection()
	return until, nil
}

// AcceptFiles : l'état actuel des fichiers devient la référence (intervention connue).
func (a *Agent) AcceptFiles() error {
	p := a.Status().Pos
	if p.Kind != "bureau" {
		return fmt.Errorf("POS Marwa Bureau n'est pas installé sur cet ordinateur")
	}
	cur, err := scanProgram(p.Dir, nil)
	if err != nil {
		return err
	}
	a.saveBaseline(baseline{Version: posVersion(p.Dir), Files: cur, At: a.Now()})
	a.saveBaselineDiff(nil)
	a.clear("fichiers_pos_modifies", "", "état actuel accepté par l'administrateur")
	_ = a.S.AddJournal("fichiers de POS Marwa acceptés", "administrateur", fmt.Sprintf("%d fichiers", len(cur)), a.Now())
	go a.CheckProtection()
	return nil
}

// ReleaseLocks : désinstallation de MARWA GUARDIAN : POS Marwa redevient désinstallable normalement.
func ReleaseLocks(posDir string) {
	if posDir == "" {
		return
	}
	_ = platform.UnlockFile(uninstallerPath(posDir))
}
