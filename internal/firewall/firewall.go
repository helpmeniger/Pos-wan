// Package firewall manages Windows Defender Firewall rules following least privilege.
// Every rule created by MARWA SERVER MANAGER belongs to the group "MARWA Server Manager"
// so it can be listed and removed without touching any other rule.
// The firewall is never disabled by this package.
package firewall

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

// Group is the rule group of all rules created by the manager.
const Group = "MARWA Server Manager"

// DatabasePorts are ports that must never be exposed to the Internet.
var DatabasePorts = map[int]string{3306: "MySQL/MariaDB", 1433: "SQL Server", 5432: "PostgreSQL", 27017: "MongoDB", 6379: "Redis", 33060: "MySQL X"}

// SensitivePorts are administration ports that should not be exposed.
var SensitivePorts = map[int]string{3389: "Bureau à distance (RDP)", 445: "Partage de fichiers SMB", 5985: "WinRM", 135: "RPC"}

// Profile is a firewall profile (Domain, Private, Public).
type Profile struct {
	Name           string `json:"name"`
	Enabled        bool   `json:"enabled"`
	DefaultInbound string `json:"default_inbound"`
}

// Rule is a firewall rule.
type Rule struct {
	Name      string `json:"name"`
	Display   string `json:"display"`
	Enabled   bool   `json:"enabled"`
	Action    string `json:"action"`
	Direction string `json:"direction"`
	Ports     string `json:"ports"`
	Protocol  string `json:"protocol"`
	Program   string `json:"program"`
	Remote    string `json:"remote"`
	Profile   string `json:"profile"`
	Ours      bool   `json:"ours"`
}

// Status is the state of the firewall.
type Status struct {
	Profiles []Profile `json:"profiles"`
	Ours     []Rule    `json:"ours"`
	Related  []Rule    `json:"related"`
}

// AllEnabled reports whether every profile is enabled.
func (s *Status) AllEnabled() bool {
	if len(s.Profiles) == 0 {
		return false
	}
	for _, p := range s.Profiles {
		if !p.Enabled {
			return false
		}
	}
	return true
}

// Manager drives the Windows firewall.
type Manager struct{ R sysexec.Runner }

func ruleSelect() string {
	return `ForEach-Object { $pf=$_|Get-NetFirewallPortFilter; $af=$_|Get-NetFirewallApplicationFilter; $ad=$_|Get-NetFirewallAddressFilter;
@{name=$_.Name;display=$_.DisplayName;enabled=([string]$_.Enabled -eq 'True');action=[string]$_.Action;dir=[string]$_.Direction;
ports=[string](@($pf.LocalPort) -join ',');proto=[string]$pf.Protocol;program=[string]$af.Program;remote=[string](@($ad.RemoteAddress) -join ',');profile=[string]$_.Profile;group=[string]$_.Group} }`
}

// Status reads profiles, rules of the manager and rules affecting watched ports.
func (m *Manager) Status(ctx context.Context, watch []int) (*Status, error) {
	ws := make([]string, 0, len(watch))
	for _, p := range watch {
		ws = append(ws, "'"+strconv.Itoa(p)+"'")
	}
	if len(ws) == 0 {
		ws = append(ws, "'80'")
	}
	script := `$prof=@(Get-NetFirewallProfile | ForEach-Object { @{name=[string]$_.Name;enabled=([string]$_.Enabled -eq 'True');inbound=[string]$_.DefaultInboundAction} })
$ours=@(Get-NetFirewallRule -Group ` + sysexec.Quote(Group) + ` -ErrorAction SilentlyContinue | ` + ruleSelect() + `)
$watch=@(` + strings.Join(ws, ",") + `)
$rel=@(Get-NetFirewallPortFilter -Protocol TCP -ErrorAction SilentlyContinue | Where-Object { $lp=@($_.LocalPort); @($watch | Where-Object { $lp -contains $_ }).Count -gt 0 } | Get-NetFirewallRule | Where-Object { [string]$_.Enabled -eq 'True' -and [string]$_.Direction -eq 'Inbound' } | ` + ruleSelect() + `)
@{profiles=$prof;ours=$ours;related=$rel} | ConvertTo-Json -Depth 5 -Compress`
	out, err := m.R.PowerShell(ctx, script)
	if err != nil {
		return nil, err
	}
	return ParseStatus(out)
}

type rawRule struct {
	Name    string `json:"name"`
	Display string `json:"display"`
	Enabled bool   `json:"enabled"`
	Action  string `json:"action"`
	Dir     string `json:"dir"`
	Ports   string `json:"ports"`
	Proto   string `json:"proto"`
	Program string `json:"program"`
	Remote  string `json:"remote"`
	Profile string `json:"profile"`
	Group   string `json:"group"`
}

func (r rawRule) rule() Rule {
	return Rule{Name: r.Name, Display: r.Display, Enabled: r.Enabled, Action: r.Action, Direction: r.Dir, Ports: r.Ports,
		Protocol: r.Proto, Program: r.Program, Remote: r.Remote, Profile: r.Profile, Ours: r.Group == Group}
}

// ParseStatus decodes the status script output.
func ParseStatus(out []byte) (*Status, error) {
	var raw struct {
		Profiles []struct {
			Name    string `json:"name"`
			Enabled bool   `json:"enabled"`
			Inbound string `json:"inbound"`
		} `json:"profiles"`
		Ours    []rawRule `json:"ours"`
		Related []rawRule `json:"related"`
	}
	s := strings.TrimPrefix(strings.TrimSpace(string(out)), "\ufeff")
	if err := json.Unmarshal([]byte(s), &raw); err != nil {
		return nil, fmt.Errorf("lecture de l'état du pare-feu: %w", err)
	}
	st := &Status{}
	for _, p := range raw.Profiles {
		st.Profiles = append(st.Profiles, Profile{Name: p.Name, Enabled: p.Enabled, DefaultInbound: p.Inbound})
	}
	for _, r := range raw.Ours {
		st.Ours = append(st.Ours, r.rule())
	}
	for _, r := range raw.Related {
		st.Related = append(st.Related, r.rule())
	}
	return st, nil
}

// PortsOf parses a LocalPort string ("80,443", "8000-8010", "Any").
func PortsOf(s string) (ports []int, any bool) {
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if strings.EqualFold(p, "Any") {
			return nil, true
		}
		if a, b, ok := strings.Cut(p, "-"); ok {
			x, e1 := strconv.Atoi(a)
			y, e2 := strconv.Atoi(b)
			if e1 == nil && e2 == nil && y-x < 70000 {
				for i := x; i <= y; i++ {
					ports = append(ports, i)
				}
			}
			continue
		}
		if n, err := strconv.Atoi(p); err == nil {
			ports = append(ports, n)
		}
	}
	return ports, false
}

func covers(r Rule, port int) bool {
	ps, any := PortsOf(r.Ports)
	if any {
		return true
	}
	for _, p := range ps {
		if p == port {
			return true
		}
	}
	return false
}

// AllowsInbound reports whether an enabled allow rule covers the port (optionally for program).
func (s *Status) AllowsInbound(port int, program string) bool {
	for _, r := range append(append([]Rule{}, s.Ours...), s.Related...) {
		if !r.Enabled || !strings.EqualFold(r.Action, "Allow") || !strings.EqualFold(r.Direction, "Inbound") || !covers(r, port) {
			continue
		}
		if program == "" || r.Program == "" || strings.EqualFold(r.Program, "Any") || strings.EqualFold(filepath.Clean(r.Program), filepath.Clean(program)) {
			return true
		}
	}
	return false
}

// BlockingRules returns enabled block rules covering the port.
func (s *Status) BlockingRules(port int) []Rule {
	var out []Rule
	for _, r := range s.Related {
		if r.Enabled && strings.EqualFold(r.Action, "Block") && strings.EqualFold(r.Direction, "Inbound") && covers(r, port) {
			out = append(out, r)
		}
	}
	return out
}

// ExposingRules returns allow rules opening the port to any remote address.
func (s *Status) ExposingRules(port int) []Rule {
	var out []Rule
	for _, r := range s.Related {
		if r.Enabled && strings.EqualFold(r.Action, "Allow") && strings.EqualFold(r.Direction, "Inbound") && covers(r, port) && (r.Remote == "" || strings.EqualFold(r.Remote, "Any")) {
			out = append(out, r)
		}
	}
	return out
}

// HasOurBlock reports whether the manager already blocks Internet access to the port.
func (s *Status) HasOurBlock(port int) bool {
	for _, r := range s.Ours {
		if r.Enabled && strings.EqualFold(r.Action, "Block") && covers(r, port) {
			return true
		}
	}
	return false
}

// RuleName returns the deterministic name of a rule created by the manager.
func RuleName(kind string, ports []int) string {
	sorted := append([]int{}, ports...)
	sort.Ints(sorted)
	parts := make([]string, len(sorted))
	for i, p := range sorted {
		parts[i] = strconv.Itoa(p)
	}
	return "MARWA-" + kind + "-TCP-" + strings.Join(parts, "-")
}

// AllowInbound creates an inbound allow rule for TCP ports, restricted to program when given.
// Returns the rule name. Existing rules with the same name are replaced.
func (m *Manager) AllowInbound(ctx context.Context, ports []int, program, description string) (string, error) {
	if len(ports) == 0 {
		return "", errors.New("aucun port")
	}
	ps := make([]string, len(ports))
	for i, p := range ports {
		if p < 1 || p > 65535 {
			return "", fmt.Errorf("port invalide %d", p)
		}
		if _, db := DatabasePorts[p]; db {
			return "", fmt.Errorf("refus : le port %d (%s) ne doit jamais être ouvert vers Internet", p, DatabasePorts[p])
		}
		ps[i] = "'" + strconv.Itoa(p) + "'"
	}
	name := RuleName("IN", ports)
	script := `Remove-NetFirewallRule -Name ` + sysexec.Quote(name) + ` -ErrorAction SilentlyContinue
New-NetFirewallRule -Name ` + sysexec.Quote(name) + ` -DisplayName ` + sysexec.Quote("MARWA - "+description) +
		` -Group ` + sysexec.Quote(Group) + ` -Direction Inbound -Action Allow -Protocol TCP -LocalPort @(` + strings.Join(ps, ",") + `) -Profile Any -EdgeTraversalPolicy Block`
	if program != "" {
		script += ` -Program ` + sysexec.Quote(program)
	}
	script += ` | Out-Null`
	_, err := m.R.PowerShell(ctx, script)
	return name, err
}

// PublicRanges are all globally routable ranges (used to block Internet while keeping the LAN).
var PublicRanges = []string{
	"1.0.0.0-9.255.255.255", "11.0.0.0-100.63.255.255", "100.128.0.0-126.255.255.255", "128.0.0.0-169.253.255.255",
	"169.255.0.0-172.15.255.255", "172.32.0.0-192.167.255.255", "192.169.0.0-223.255.255.255", "2000::/3",
}

// BlockFromInternet blocks inbound access to a port from public addresses (LAN keeps access).
func (m *Manager) BlockFromInternet(ctx context.Context, port int, label string) (string, error) {
	if port < 1 || port > 65535 {
		return "", errors.New("port invalide")
	}
	q := make([]string, len(PublicRanges))
	for i, r := range PublicRanges {
		q[i] = sysexec.Quote(r)
	}
	name := RuleName("BLOCK-INTERNET", []int{port})
	script := `Remove-NetFirewallRule -Name ` + sysexec.Quote(name) + ` -ErrorAction SilentlyContinue
New-NetFirewallRule -Name ` + sysexec.Quote(name) + ` -DisplayName ` + sysexec.Quote("MARWA - Bloquer Internet "+label) +
		` -Group ` + sysexec.Quote(Group) + ` -Direction Inbound -Action Block -Protocol TCP -LocalPort '` + strconv.Itoa(port) +
		`' -RemoteAddress @(` + strings.Join(q, ",") + `) -Profile Any | Out-Null`
	_, err := m.R.PowerShell(ctx, script)
	return name, err
}

// RemoveRule removes a rule created by the manager (rules outside the group are refused).
func (m *Manager) RemoveRule(ctx context.Context, name string) error {
	if !strings.HasPrefix(name, "MARWA-") {
		return errors.New("seules les règles créées par MARWA SERVER MANAGER peuvent être supprimées ici")
	}
	if err := sysexec.SafeName(name); err != nil {
		return err
	}
	_, err := m.R.PowerShell(ctx, `Get-NetFirewallRule -Name `+sysexec.Quote(name)+` -ErrorAction SilentlyContinue | Where-Object { $_.Group -eq `+sysexec.Quote(Group)+` } | Remove-NetFirewallRule`)
	return err
}

// EnableAllProfiles turns the firewall on for every profile (never off).
func (m *Manager) EnableAllProfiles(ctx context.Context) error {
	_, err := m.R.PowerShell(ctx, `Set-NetFirewallProfile -Profile Domain,Public,Private -Enabled True`)
	return err
}

// Export saves the complete firewall policy (.wfw).
func (m *Manager) Export(ctx context.Context, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	_, err := m.R.Run(ctx, "netsh", "advfirewall", "export", path)
	return err
}

// Import restores a complete firewall policy (.wfw).
func (m *Manager) Import(ctx context.Context, path string) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	_, err := m.R.Run(ctx, "netsh", "advfirewall", "import", path)
	return err
}
