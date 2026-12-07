package apps

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/helpmeniger/pos-wan/internal/ports"
	"github.com/helpmeniger/pos-wan/internal/store"
)

func touch(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDetectWampWithPOSMarwaAndLaravel(t *testing.T) {
	root := filepath.Join(t.TempDir(), "wamp64")
	www := filepath.Join(root, "www")
	touch(t, filepath.Join(www, "pos-marwa", "artisan"), "")
	touch(t, filepath.Join(www, "pos-marwa", "public", "index.php"), "<?php")
	touch(t, filepath.Join(www, "pos-marwa", ".env"), "APP_NAME=POS\nDB_CONNECTION=mysql\nDB_HOST=127.0.0.1\nDB_PORT=3307\nDB_DATABASE=posdb\nDB_PASSWORD=secret\n")
	touch(t, filepath.Join(www, "gestion", "index.php"), "<?php")
	touch(t, filepath.Join(www, "vitrine", "index.html"), "<html>")
	touch(t, filepath.Join(www, "vide", "readme.txt"), "")
	touch(t, filepath.Join(root, "bin", "apache", "apache2.4.58", "conf", "httpd.conf"), "ServerRoot x\nListen 0.0.0.0:8080\n")

	d := (&Detector{Roots: []string{root}}).Detect([]ports.Listener{{Port: 3307, Process: "mysqld", Service: "wampmysqld64"}, {Port: 3000, Process: "node", Path: `C:\apps\api\node.exe`}})
	if len(d.Stacks) != 1 || d.Stacks[0].Name != "WampServer" {
		t.Fatalf("piles : %+v", d.Stacks)
	}
	by := map[string]Candidate{}
	for _, c := range d.Candidates {
		by[c.Name] = c
	}
	pos, ok := by["POS MARWA"]
	if !ok || d.Candidates[0].Name != "POS MARWA" {
		t.Fatalf("POS MARWA doit être détecté en premier : %+v", d.Candidates)
	}
	if pos.LocalURL != "http://127.0.0.1:8080/pos-marwa/public" || pos.Technology != "Laravel (PHP)" || pos.WindowsService != "wampapache64" {
		t.Fatalf("POS MARWA : %+v", pos)
	}
	if pos.DatabaseKind != "mysql" || pos.DatabasePort != 3307 || pos.DatabaseName != "posdb" {
		t.Fatalf("base lue depuis .env : %+v", pos)
	}
	if by["gestion"].Technology != "PHP" || by["vitrine"].Technology != "Site statique" {
		t.Fatalf("autres applications : %+v", d.Candidates)
	}
	if _, ok := by["vide"]; ok {
		t.Fatal("un dossier sans application ne doit pas être proposé")
	}
	if len(d.Databases) != 1 || d.Databases[0].DatabasePort != 3307 {
		t.Fatalf("bases : %+v", d.Databases)
	}
	foundNode := false
	for _, c := range d.Candidates {
		if c.Technology == "Node.js" && c.LocalPort == 3000 {
			foundNode = true
		}
	}
	if !foundNode {
		t.Fatalf("application Node.js sur port 3000 non détectée : %+v", d.Candidates)
	}
}

func TestDetectXAMPP(t *testing.T) {
	root := filepath.Join(t.TempDir(), "xampp")
	touch(t, filepath.Join(root, "htdocs", "marwa_pos", "artisan"), "")
	touch(t, filepath.Join(root, "htdocs", "marwa_pos", "public", "index.php"), "")
	d := (&Detector{Roots: []string{root}}).Detect(nil)
	if len(d.Stacks) != 1 || d.Stacks[0].Name != "XAMPP" || len(d.Candidates) != 1 {
		t.Fatalf("%+v", d)
	}
	if c := d.Candidates[0]; c.Preset != "POS MARWA" || c.WindowsService != "Apache2.4" || c.LocalURL != "http://127.0.0.1/marwa_pos/public" {
		t.Fatalf("%+v", c)
	}
}

func TestValidate(t *testing.T) {
	ok := &store.Application{Name: "POS", LocalURL: "http://127.0.0.1/pos-marwa/public/", PublicHost: "POS.Example.com", Enabled: true, HTTPS: true}
	if err := Validate(ok); err != nil {
		t.Fatal(err)
	}
	if ok.LocalPort != 80 || ok.PublicHost != "pos.example.com" || ok.LocalURL != "http://127.0.0.1/pos-marwa/public" {
		t.Fatalf("normalisation : %+v", ok)
	}
	bad := []*store.Application{
		{Name: "", LocalURL: "http://127.0.0.1/"},
		{Name: "x", LocalURL: "http://8.8.8.8/"},                                               // not local
		{Name: "x", LocalURL: "http://127.0.0.1/", Enabled: true, HTTPS: true},                 // no public host
		{Name: "x", LocalURL: "http://127.0.0.1/", PublicHost: "a.example.com", Enabled: true}, // HTTPS mandatory
		{Name: "x", LocalURL: "http://127.0.0.1/", PublicHost: "203.0.113.4"},                  // IP not a domain
		{Name: "x", LocalURL: "http://127.0.0.1:8080/", LocalPort: 80},                         // port mismatch
		{Name: "x", LocalURL: "http://127.0.0.1/", WindowsService: "a; Stop-Computer"},         // injection
	}
	for i, a := range bad {
		if err := Validate(a); err == nil {
			t.Errorf("cas %d accepté à tort : %+v", i, a)
		}
	}
}
