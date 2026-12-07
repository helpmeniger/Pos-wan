// Package diag is the diagnostic engine: from collected facts (Snapshot) it produces
// findings (problem, severity, component, cause, result, solution, automatic repair)
// and a diagnostic tree locating precisely where external access is blocked.
// The analysis is pure (no I/O) so that every scenario can be tested.
package diag

import (
	"time"

	"github.com/helpmeniger/pos-wan/internal/certs"
	"github.com/helpmeniger/pos-wan/internal/dbcheck"
	"github.com/helpmeniger/pos-wan/internal/dnsmgr"
	"github.com/helpmeniger/pos-wan/internal/external"
	"github.com/helpmeniger/pos-wan/internal/firewall"
	"github.com/helpmeniger/pos-wan/internal/nat"
	"github.com/helpmeniger/pos-wan/internal/netinfo"
	"github.com/helpmeniger/pos-wan/internal/ports"
	"github.com/helpmeniger/pos-wan/internal/proxy"
	"github.com/helpmeniger/pos-wan/internal/publicip"
	"github.com/helpmeniger/pos-wan/internal/store"
	"github.com/helpmeniger/pos-wan/internal/sysinfo"
)

// AppFacts are the facts collected for one application.
type AppFacts struct {
	App           *store.Application `json:"app"`
	LocalTCP      bool               `json:"local_tcp"`
	LocalTCPError string             `json:"local_tcp_error,omitempty"`
	Local         *ports.HTTPProbe   `json:"local"`
	ViaProxy      int                `json:"via_proxy_status"` // status returned by the proxy routing (in-process)
	ViaProxyError string             `json:"via_proxy_error,omitempty"`
	ServiceStatus string             `json:"service_status"`
	DB            *dbcheck.Result    `json:"db,omitempty"`
	DBService     string             `json:"db_service,omitempty"`
	DBServiceStat string             `json:"db_service_status,omitempty"`
	DNS           *dnsmgr.Check      `json:"dns,omitempty"`
	DomainID      int64              `json:"domain_id,omitempty"`
	DomainDDNS    bool               `json:"domain_ddns,omitempty"`
	Cert          *certs.Info        `json:"cert,omitempty"`
	External      *external.Result   `json:"external,omitempty"`
}

// MappingFacts describe a required port forwarding.
type MappingFacts struct {
	External int    `json:"external"`
	Internal int    `json:"internal"`
	Verified string `json:"verified"` // yes, no, unknown
	Method   string `json:"method"`
}

// ISPTest is the result of the operator port blocking test.
type ISPTest struct {
	Done        bool   `json:"done"`
	AltPort     int    `json:"alt_port"`
	AltResult   string `json:"alt_result"`
	BlockedPort []int  `json:"blocked_ports"`
	Detail      string `json:"detail"`
}

// Snapshot gathers all facts of a diagnostic run.
type Snapshot struct {
	StartedAt     time.Time              `json:"started_at"`
	Kind          string                 `json:"kind"`
	ExePath       string                 `json:"exe_path"`
	System        *sysinfo.Info          `json:"system"`
	SystemErr     string                 `json:"system_error,omitempty"`
	Network       *netinfo.Info          `json:"network"`
	NetworkErr    string                 `json:"network_error,omitempty"`
	Conn          *netinfo.Connectivity  `json:"connectivity"`
	Public        *publicip.Result       `json:"public"`
	Router        *nat.RouterInfo        `json:"router"`
	NAT           nat.Analysis           `json:"nat"`
	Listeners     []ports.Listener       `json:"listeners"`
	ListenersErr  string                 `json:"listeners_error,omitempty"`
	Firewall      *firewall.Status       `json:"firewall"`
	FirewallErr   string                 `json:"firewall_error,omitempty"`
	Proxy         proxy.Status           `json:"proxy"`
	HTTPPort      int                    `json:"http_port"`
	HTTPSPort     int                    `json:"https_port"`
	Apps          []*AppFacts            `json:"apps"`
	Mappings      []MappingFacts         `json:"mappings"`
	IPChanges30d  int                    `json:"ip_changes_30d"`
	IPHistoryDays int                    `json:"ip_history_days"`
	Ext80         *external.Result       `json:"ext80,omitempty"`
	Ext443        *external.Result       `json:"ext443,omitempty"`
	ISP           *ISPTest               `json:"isp,omitempty"`
	ExternalRan   bool                   `json:"external_ran"`
	KillSwitch    bool                   `json:"kill_switch"`
	Trees         map[string][]TreeNode  `json:"trees"`
	Duration      time.Duration          `json:"duration"`
	Errors        []string               `json:"errors,omitempty"`
}

// Published returns applications enabled for publication.
func (s *Snapshot) Published() []*AppFacts {
	var out []*AppFacts
	for _, a := range s.Apps {
		if a.App.Enabled && a.App.PublicHost != "" {
			out = append(out, a)
		}
	}
	return out
}

// LocalIP returns the primary local IPv4.
func (s *Snapshot) LocalIP() string {
	if s.Network == nil {
		return ""
	}
	return s.Network.LocalIP()
}

// PublicIPv4 returns the detected public IPv4.
func (s *Snapshot) PublicIPv4() string {
	if s.Public == nil {
		return ""
	}
	return s.Public.IPv4
}
