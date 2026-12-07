// Package apps detects web stacks and applications installed on the server
// (WampServer, XAMPP, Laragon, Apache, Nginx, IIS, PHP, Laravel, Node.js, Python, POS MARWA)
// and validates application definitions. Detection is read-only.
package apps

import (
	"bufio"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/helpmeniger/pos-wan/internal/ports"
	"github.com/helpmeniger/pos-wan/internal/store"
)

// Stack is an installed web stack or server.
type Stack struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	WebRoot  string `json:"web_root"`
	Version  string `json:"version"`
	Services string `json:"services"`
}

// Candidate is an application found on disk or on a port, proposed for publication.
type Candidate struct {
	Name           string `json:"name"`
	Folder         string `json:"folder"`
	LocalURL       string `json:"local_url"`
	LocalPort      int    `json:"local_port"`
	AppType        string `json:"app_type"`
	Technology     string `json:"technology"`
	DatabaseKind   string `json:"database_kind"`
	DatabaseHost   string `json:"database_host"`
	DatabasePort   int    `json:"database_port"`
	DatabaseName   string `json:"database_name"`
	WindowsService string `json:"windows_service"`
	Source         string `json:"source"`
	Preset         string `json:"preset"`
}

// Detection is the full result.
type Detection struct {
	Stacks     []Stack     `json:"stacks"`
	Candidates []Candidate `json:"candidates"`
	Databases  []Candidate `json:"databases"`
}

// Detector scans the file system and listeners.
type Detector struct {
	// Roots to inspect for stacks (defaults to the usual Windows locations).
	Roots []string
}

// DefaultRoots returns the usual installation folders on all fixed drives.
func DefaultRoots() []string {
	var out []string
	for _, d := range []string{"C:", "D:", "E:"} {
		for _, n := range []string{"wamp64", "wamp", "xampp", "laragon", "nginx", "Apache24", "inetpub"} {
			out = append(out, d+`\`+n)
		}
	}
	return out
}

// Detect scans for stacks, applications and database servers.
func (d *Detector) Detect(listeners []ports.Listener) *Detection {
	det := &Detection{}
	roots := d.Roots
	if roots == nil {
		roots = DefaultRoots()
	}
	webPort := 80
	for _, l := range listeners {
		if isWebProcess(l.Process) && l.Port == 80 {
			webPort = 80
			break
		} else if isWebProcess(l.Process) && (l.Port == 8080 || l.Port == 8000) {
			webPort = l.Port
		}
	}
	for _, root := range roots {
		st, ok := identifyStack(root)
		if !ok {
			continue
		}
		det.Stacks = append(det.Stacks, st)
		if st.WebRoot == "" {
			continue
		}
		port := webPort
		if p := apacheListenPort(st.Path); p > 0 {
			port = p
		}
		det.Candidates = append(det.Candidates, ScanWebRoot(st.WebRoot, port, st.Name)...)
	}
	// Applications running on their own port (Node.js, Python, custom).
	seen := map[int]bool{}
	for _, c := range det.Candidates {
		seen[c.LocalPort] = true
	}
	for _, l := range listeners {
		tech := techOfProcess(l.Process)
		if tech == "" || seen[l.Port] {
			continue
		}
		if tech == "MySQL" || tech == "MariaDB" || tech == "PostgreSQL" || tech == "SQL Server" {
			det.Databases = append(det.Databases, Candidate{Name: tech, LocalPort: l.Port, Technology: tech,
				DatabaseKind: strings.ToLower(strings.ReplaceAll(tech, " ", "")), DatabaseHost: "127.0.0.1",
				DatabasePort: l.Port, WindowsService: l.Service, Source: "port " + strconv.Itoa(l.Port) + " (" + l.Process + ")"})
			continue
		}
		if isWebProcess(l.Process) {
			continue // served sites are listed from the web roots
		}
		seen[l.Port] = true
		det.Candidates = append(det.Candidates, Candidate{
			Name: fmt.Sprintf("%s (port %d)", tech, l.Port), LocalURL: fmt.Sprintf("http://127.0.0.1:%d/", l.Port),
			LocalPort: l.Port, AppType: "web", Technology: tech, WindowsService: l.Service, Folder: filepath.Dir(l.Path),
			Source: "processus " + l.Process,
		})
	}
	sort.SliceStable(det.Candidates, func(i, j int) bool {
		if (det.Candidates[i].Preset != "") != (det.Candidates[j].Preset != "") {
			return det.Candidates[i].Preset != ""
		}
		return det.Candidates[i].Name < det.Candidates[j].Name
	})
	return det
}

func isWebProcess(p string) bool {
	p = strings.ToLower(p)
	return p == "httpd" || p == "nginx" || p == "system" || p == "w3wp" || p == "caddy"
}

func techOfProcess(p string) string {
	switch strings.ToLower(p) {
	case "node":
		return "Node.js"
	case "python", "pythonw", "uvicorn", "gunicorn", "waitress-serve":
		return "Python"
	case "php", "php-cgi":
		return "PHP"
	case "java", "javaw":
		return "Java"
	case "dotnet":
		return ".NET"
	case "mysqld":
		return "MySQL"
	case "mariadbd":
		return "MariaDB"
	case "postgres":
		return "PostgreSQL"
	case "sqlservr":
		return "SQL Server"
	}
	return ""
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func identifyStack(root string) (Stack, bool) {
	base := strings.ToLower(filepath.Base(root))
	switch {
	case strings.HasPrefix(base, "wamp") && exists(filepath.Join(root, "www")):
		return Stack{Name: "WampServer", Path: root, WebRoot: filepath.Join(root, "www"), Version: firstVersionDir(filepath.Join(root, "bin", "apache")),
			Services: "wampapache64, wampmysqld64, wampmariadb64"}, true
	case base == "xampp" && exists(filepath.Join(root, "htdocs")):
		return Stack{Name: "XAMPP", Path: root, WebRoot: filepath.Join(root, "htdocs"), Services: "Apache2.4, mysql"}, true
	case base == "laragon" && exists(filepath.Join(root, "www")):
		return Stack{Name: "Laragon", Path: root, WebRoot: filepath.Join(root, "www")}, true
	case base == "nginx" && exists(filepath.Join(root, "conf", "nginx.conf")):
		return Stack{Name: "Nginx", Path: root, WebRoot: filepath.Join(root, "html"), Services: "nginx"}, true
	case base == "apache24" && exists(filepath.Join(root, "conf", "httpd.conf")):
		return Stack{Name: "Apache", Path: root, WebRoot: filepath.Join(root, "htdocs"), Services: "Apache2.4"}, true
	case base == "inetpub" && exists(filepath.Join(root, "wwwroot")):
		return Stack{Name: "IIS", Path: root, WebRoot: filepath.Join(root, "wwwroot"), Services: "W3SVC"}, true
	}
	return Stack{}, false
}

func firstVersionDir(dir string) string {
	es, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range es {
		if e.IsDir() {
			return e.Name()
		}
	}
	return ""
}

var listenRe = regexp.MustCompile(`(?m)^\s*Listen\s+(?:[\d.\[\]:]+:)?(\d+)`)

// apacheListenPort reads the first Listen directive of the stack's httpd.conf.
func apacheListenPort(stackPath string) int {
	matches, _ := filepath.Glob(filepath.Join(stackPath, "bin", "apache", "*", "conf", "httpd.conf"))
	matches = append(matches, filepath.Join(stackPath, "apache", "conf", "httpd.conf"), filepath.Join(stackPath, "conf", "httpd.conf"))
	for _, m := range matches {
		b, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		if s := listenRe.FindSubmatch(b); s != nil {
			p, _ := strconv.Atoi(string(s[1]))
			return p
		}
	}
	return 0
}

// ScanWebRoot inspects the sub-folders of a web root (one level, plus Laravel public/).
func ScanWebRoot(root string, port int, stack string) []Candidate {
	es, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	host := "127.0.0.1"
	if port != 80 {
		host = "127.0.0.1:" + strconv.Itoa(port)
	}
	var out []Candidate
	for _, e := range es {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || strings.EqualFold(e.Name(), "wampthemes") || strings.EqualFold(e.Name(), "wamplangues") || strings.EqualFold(e.Name(), "dashboard") {
			continue
		}
		dir := filepath.Join(root, e.Name())
		c := Candidate{Name: e.Name(), Folder: dir, LocalPort: port, AppType: "web", Source: stack}
		esc := url.PathEscape(e.Name())
		switch {
		case exists(filepath.Join(dir, "artisan")) && exists(filepath.Join(dir, "public", "index.php")):
			c.Technology = "Laravel (PHP)"
			c.LocalURL = "http://" + host + "/" + esc + "/public"
			fillFromDotEnv(&c, filepath.Join(dir, ".env"))
		case exists(filepath.Join(dir, "index.php")) || exists(filepath.Join(dir, "public", "index.php")):
			c.Technology = "PHP"
			c.LocalURL = "http://" + host + "/" + esc
			if !exists(filepath.Join(dir, "index.php")) {
				c.LocalURL += "/public"
			}
			fillFromDotEnv(&c, filepath.Join(dir, ".env"))
		case exists(filepath.Join(dir, "index.html")) || exists(filepath.Join(dir, "index.htm")):
			c.Technology = "Site statique"
			c.LocalURL = "http://" + host + "/" + esc
		case exists(filepath.Join(dir, "package.json")):
			c.Technology = "Node.js"
			c.LocalURL = "http://" + host + "/" + esc
		default:
			continue
		}
		if IsPOSMarwa(e.Name()) {
			c.Preset = "POS MARWA"
			c.Name = "POS MARWA"
			c.LocalURL = "http://" + host + "/" + esc + "/public"
			if c.DatabaseKind == "" {
				c.DatabaseKind, c.DatabaseHost, c.DatabasePort = "mysql", "127.0.0.1", 3306
			}
		}
		switch strings.ToLower(stack) {
		case "wampserver":
			c.WindowsService = "wampapache64"
		case "xampp", "apache":
			c.WindowsService = "Apache2.4"
		case "nginx":
			c.WindowsService = "nginx"
		case "iis":
			c.WindowsService = "W3SVC"
		}
		out = append(out, c)
	}
	return out
}

// IsPOSMarwa reports whether a folder name looks like POS MARWA.
func IsPOSMarwa(name string) bool {
	n := strings.ToLower(strings.NewReplacer("-", "", "_", "", " ", "").Replace(name))
	return strings.Contains(n, "posmarwa") || n == "marwapos"
}

// fillFromDotEnv reads database settings from a Laravel-style .env (passwords are never read into memory).
func fillFromDotEnv(c *Candidate, path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		switch strings.TrimSpace(k) {
		case "DB_CONNECTION":
			c.DatabaseKind = v
		case "DB_HOST":
			c.DatabaseHost = v
		case "DB_PORT":
			c.DatabasePort, _ = strconv.Atoi(v)
		case "DB_DATABASE":
			c.DatabaseName = v
		}
	}
}

// ---------- validation ----------

var hostRe = regexp.MustCompile(`^(?i)[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)

// ValidHost validates a public host name.
func ValidHost(h string) bool { return len(h) <= 253 && hostRe.MatchString(h) && net.ParseIP(h) == nil }

// Validate checks an application definition and normalizes it.
func Validate(a *store.Application) error {
	a.Name = strings.TrimSpace(a.Name)
	if a.Name == "" || len(a.Name) > 80 {
		return fmt.Errorf("nom de projet obligatoire (80 caractères maximum)")
	}
	u, err := url.Parse(strings.TrimSpace(a.LocalURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("adresse locale invalide (ex. http://127.0.0.1/pos-marwa/public)")
	}
	h := u.Hostname()
	ip := net.ParseIP(h)
	if !(h == "localhost" || (ip != nil && (ip.IsLoopback() || ip.IsPrivate()))) {
		return fmt.Errorf("l'adresse locale doit désigner cette machine ou le réseau local (127.0.0.1, localhost ou IP privée)")
	}
	p := u.Port()
	if p == "" {
		p = "80"
		if u.Scheme == "https" {
			p = "443"
		}
	}
	port, _ := strconv.Atoi(p)
	if a.LocalPort == 0 {
		a.LocalPort = port
	}
	if a.LocalPort != port {
		return fmt.Errorf("le port (%d) ne correspond pas à l'adresse locale (%d)", a.LocalPort, port)
	}
	if a.LocalPort < 1 || a.LocalPort > 65535 {
		return fmt.Errorf("port invalide")
	}
	a.LocalURL = strings.TrimRight(u.String(), "/")
	if a.LocalURL == u.Scheme+"://"+u.Host {
		a.LocalURL += "/"
	}
	a.PublicHost = strings.ToLower(strings.TrimSpace(a.PublicHost))
	if a.PublicHost != "" && !ValidHost(a.PublicHost) {
		return fmt.Errorf("adresse publique invalide : indiquez un nom de domaine (ex. pos.mondomaine.com)")
	}
	if a.Enabled && a.PublicHost == "" {
		return fmt.Errorf("une adresse publique (nom de domaine) est nécessaire pour publier l'application")
	}
	if a.Enabled && !a.HTTPS {
		return fmt.Errorf("HTTPS est obligatoire pour une publication sur Internet")
	}
	if a.AppType == "" {
		a.AppType = "web"
	}
	if a.WindowsService != "" && !regexp.MustCompile(`^[A-Za-z0-9 _.\-$]{1,128}$`).MatchString(a.WindowsService) {
		return fmt.Errorf("nom de service Windows invalide")
	}
	return nil
}

// DefaultBlockedPaths are blocked for every published application.
const DefaultBlockedPaths = "/.env\n/.git\n/.svn\n/phpmyadmin\n/phpMyAdmin\n/adminer\n/server-status\n/server-info\n/storage/logs\n/vendor/\n/composer.json\n/composer.lock\n/web.config\n*.sql\n*.bak\n*.log"

// FromCandidate converts a detection candidate into an application (not published).
func FromCandidate(c Candidate) *store.Application {
	return &store.Application{Name: c.Name, Folder: c.Folder, LocalURL: c.LocalURL, LocalPort: c.LocalPort, AppType: c.AppType,
		Technology: c.Technology, DatabaseKind: c.DatabaseKind, DatabaseHost: c.DatabaseHost, DatabasePort: c.DatabasePort,
		WindowsService: c.WindowsService, HTTPS: true, PreserveHost: true, RewriteBody: true, BlockedPaths: DefaultBlockedPaths}
}
