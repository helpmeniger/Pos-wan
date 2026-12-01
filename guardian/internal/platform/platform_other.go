//go:build !windows

package platform

// Hors Windows (essais automatiques) : mémoire, processeur, disques et processus réels de Linux ; journaux
// d'événements, services et registre lus dans le dossier d'exemples GUARDIAN_FIXTURES :
//   <journal>.xml   événements au format de « wevtutil qe /f:xml » (ex. System.xml)
//   services.json   {"nom": "running" | "stopped"}
//   registry.json   {"chemin\\valeur": "texte"}

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func fixtures() string { return os.Getenv("GUARDIAN_FIXTURES") }

func Events(log string, ids []int, since time.Time, max int) ([]Event, error) {
	raw, err := os.ReadFile(filepath.Join(fixtures(), strings.ReplaceAll(log, "/", "_")+".xml"))
	if err != nil {
		return nil, nil // journal absent : aucun événement
	}
	all, err := ParseEvents(raw)
	if err != nil {
		return nil, err
	}
	want := map[int]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var out []Event
	for _, e := range all {
		if want[e.ID] && (since.IsZero() || !e.Time.Before(since)) {
			out = append(out, e)
		}
	}
	return out, nil
}

func ReadMemory() (Memory, error) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return Memory{}, err
	}
	defer f.Close()
	var m Memory
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, _ := strings.Cut(sc.Text(), ":")
		n, _ := strconv.ParseUint(strings.Fields(v + " 0")[0], 10, 64)
		switch k {
		case "MemTotal":
			m.Total = n * 1024
		case "MemAvailable":
			m.Available = n * 1024
		}
	}
	return m, nil
}

func cpuTimes() (idle, total uint64) {
	b, _ := os.ReadFile("/proc/stat")
	line, _, _ := strings.Cut(string(b), "\n")
	for i, f := range strings.Fields(line)[1:] {
		n, _ := strconv.ParseUint(f, 10, 64)
		total += n
		if i == 3 || i == 4 {
			idle += n
		}
	}
	return
}

func CPUPercent(sample time.Duration) (float64, error) {
	i1, t1 := cpuTimes()
	time.Sleep(sample)
	i2, t2 := cpuTimes()
	if t2 <= t1 {
		return 0, nil
	}
	return 100 * (1 - float64(i2-i1)/float64(t2-t1)), nil
}

func Disks() ([]Disk, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err != nil {
		return nil, err
	}
	return []Disk{{Mount: "/", Total: st.Blocks * uint64(st.Bsize), Free: st.Bavail * uint64(st.Bsize), System: true}}, nil
}

func BootTime() time.Time {
	b, _ := os.ReadFile("/proc/stat")
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "btime ") {
			n, _ := strconv.ParseInt(strings.TrimSpace(l[6:]), 10, 64)
			return time.Unix(n, 0)
		}
	}
	return time.Time{}
}

func jsonFixture(name string) map[string]string {
	m := map[string]string{}
	b, err := os.ReadFile(filepath.Join(fixtures(), name))
	if err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func ServiceState(name string) Service {
	st, ok := jsonFixture("services.json")[name]
	return Service{Name: name, Exists: ok, Running: st == "running", State: map[string]string{"running": "en marche", "stopped": "arrêté"}[st]}
}

func ServiceNames(prefix string) []string {
	var out []string
	for k := range jsonFixture("services.json") {
		if strings.HasPrefix(strings.ToLower(k), strings.ToLower(prefix)) {
			out = append(out, k)
		}
	}
	return out
}

func RegString(path, name string) string { return jsonFixture("registry.json")[path+`\`+name] }

func ProcessRunning(exe string) bool {
	dirs, _ := os.ReadDir("/proc")
	for _, d := range dirs {
		if c, err := os.ReadFile("/proc/" + d.Name() + "/comm"); err == nil && strings.EqualFold(strings.TrimSpace(string(c)), strings.TrimSuffix(exe, ".exe")) {
			return true
		}
	}
	return false
}

func DataDir() string {
	if d := os.Getenv("GUARDIAN_DATA"); d != "" {
		return d
	}
	return "/var/lib/marwa-guardian"
}

// Volumes : essais — volumes.json des exemples ([{"root": "/chemin", "label": "NOM", "removable": true}]).
func Volumes() []Volume {
	var out []Volume
	b, err := os.ReadFile(filepath.Join(fixtures(), "volumes.json"))
	if err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

func FreeSpace(path string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, err
	}
	return st.Bavail * uint64(st.Bsize), nil
}

// LowPriority : processus détaché (essais sous Linux).
func LowPriority(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd
}

func ExeName(n string) string { return n }

// Temperatures : capteurs de Linux (/sys/class/thermal), ou fichier d'exemples temperatures.json pour les essais.
func Temperatures() ([]Temperature, error) {
	if f := fixtures(); f != "" {
		if b, err := os.ReadFile(filepath.Join(f, "temperatures.json")); err == nil {
			var t []Temperature
			if err := json.Unmarshal(b, &t); err != nil {
				return nil, err
			}
			if len(t) == 0 {
				return nil, ErrNoSensor
			}
			return t, nil
		}
	}
	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*")
	var b strings.Builder
	for _, z := range zones {
		typ, _ := os.ReadFile(filepath.Join(z, "type"))
		v, err := os.ReadFile(filepath.Join(z, "temp"))
		if err != nil {
			continue
		}
		milli, err := strconv.ParseFloat(strings.TrimSpace(string(v)), 64)
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "sys|%s (%s)|%.1f|C\n", strings.TrimSpace(string(typ)), filepath.Base(z), milli/1000)
	}
	t := ParseTemperatureLines(b.String())
	if len(t) == 0 {
		return nil, ErrNoSensor
	}
	return t, nil
}

// LockFile : hors Windows (essais) : plus aucun droit sur le fichier.
func LockFile(path string) error { return os.Chmod(path, 0) }

// UnlockFile : droits d'origine.
func UnlockFile(path string) error { return os.Chmod(path, 0o755) }

func ProtectService(string) error   { return nil }
func UnprotectService(string) error { return nil }
