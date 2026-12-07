// Package sysinfo collects information about the Windows host: version, hardware,
// resources, privileges, pending reboots and relevant Windows services.
package sysinfo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/helpmeniger/pos-wan/internal/sysexec"
)

// Disk is a logical volume.
type Disk struct {
	Drive   string  `json:"drive"`
	Label   string  `json:"label"`
	SizeGB  float64 `json:"size_gb"`
	FreeGB  float64 `json:"free_gb"`
	FreePct float64 `json:"free_pct"`
}

// PhysicalDisk is a physical drive with its health.
type PhysicalDisk struct {
	Name   string  `json:"name"`
	Health string  `json:"health"`
	Status string  `json:"status"`
	Media  string  `json:"media"`
	SizeGB float64 `json:"size_gb"`
}

// Service is a Windows service.
type Service struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Status      string `json:"status"`
	StartType   string `json:"start_type"`
}

// Info is the result of the system diagnostic.
type Info struct {
	Hostname      string         `json:"hostname"`
	OSCaption     string         `json:"os_caption"`
	OSVersion     string         `json:"os_version"`
	Build         int            `json:"build"`
	ProductType   int            `json:"product_type"`
	Edition       string         `json:"edition"`
	IsServer      bool           `json:"is_server"`
	Arch          string         `json:"arch"`
	Is64          bool           `json:"is_64"`
	Supported     bool           `json:"supported"`
	CPUName       string         `json:"cpu_name"`
	Cores         int            `json:"cores"`
	LogicalCPUs   int            `json:"logical_cpus"`
	CPULoad       float64        `json:"cpu_load"`
	RAMTotalMB    int64          `json:"ram_total_mb"`
	RAMFreeMB     int64          `json:"ram_free_mb"`
	Disks         []Disk         `json:"disks"`
	PhysicalDisks []PhysicalDisk `json:"physical_disks"`
	IsAdmin       bool           `json:"is_admin"`
	RebootPending bool           `json:"reboot_pending"`
	RebootReasons []string       `json:"reboot_reasons"`
	UptimeHours   float64        `json:"uptime_hours"`
	Services      []Service      `json:"services"`
	Platform      string         `json:"platform"`
	Note          string         `json:"note,omitempty"`
	CollectedAt   time.Time      `json:"collected_at"`
}

// RAMUsedPct returns the percentage of used memory.
func (i *Info) RAMUsedPct() float64 {
	if i.RAMTotalMB == 0 {
		return 0
	}
	return 100 * float64(i.RAMTotalMB-i.RAMFreeMB) / float64(i.RAMTotalMB)
}

// Service returns a service by name (case-insensitive).
func (i *Info) Service(name string) *Service {
	for k := range i.Services {
		if strings.EqualFold(i.Services[k].Name, name) {
			return &i.Services[k]
		}
	}
	return nil
}

// WatchedServices are the service name patterns inspected by the diagnostic.
var WatchedServices = []string{"MpsSvc", "BFE", "Dnscache", "Dhcp", "WinDefend", "W3SVC", "SSDPSRV", "upnphost",
	"iphlpsvc", "wampapache*", "wampmysqld*", "wampmariadb*", "Apache*", "MySQL*", "MariaDB*", "nginx*",
	"postgresql*", "MSSQL*", "MarwaServerManager"}

const script = `
$os=Get-CimInstance Win32_OperatingSystem
$cs=Get-CimInstance Win32_ComputerSystem
$cpus=@(Get-CimInstance Win32_Processor)
$disks=@(Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3' | ForEach-Object { @{drive=$_.DeviceID;label=[string]$_.VolumeName;size=[double]$_.Size;free=[double]$_.FreeSpace} })
$pd=@()
try { $pd=@(Get-PhysicalDisk | ForEach-Object { @{name=[string]$_.FriendlyName;health=[string]$_.HealthStatus;status=[string]$_.OperationalStatus;media=[string]$_.MediaType;size=[double]$_.Size} }) } catch {}
$reasons=@()
if (Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending') { $reasons+='Composants Windows (CBS)' }
if (Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired') { $reasons+='Windows Update' }
try { $p=(Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager' -Name PendingFileRenameOperations -ErrorAction Stop).PendingFileRenameOperations; if ($p) { $reasons+='Renommage de fichiers en attente' } } catch {}
$admin=([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
$svc=@(Get-Service -Name @(__SERVICES__) -ErrorAction SilentlyContinue | ForEach-Object { @{name=$_.Name;display=$_.DisplayName;status=[string]$_.Status;start=[string]$_.StartType} })
$load=($cpus | Measure-Object -Property LoadPercentage -Average).Average
@{hostname=$env:COMPUTERNAME;caption=$os.Caption;version=$os.Version;build=[int]$os.BuildNumber;producttype=[int]$os.ProductType;
arch=$os.OSArchitecture;cpu=$cpus[0].Name;cores=($cpus|Measure-Object NumberOfCores -Sum).Sum;logical=($cpus|Measure-Object NumberOfLogicalProcessors -Sum).Sum;
load=[double]$load;ramtotal=[double]$os.TotalVisibleMemorySize;ramfree=[double]$os.FreePhysicalMemory;disks=$disks;physical=$pd;admin=$admin;
reboot=$reasons;uptime=((Get-Date)-$os.LastBootUpTime).TotalHours;services=$svc} | ConvertTo-Json -Depth 5 -Compress
`

type raw struct {
	Hostname    string            `json:"hostname"`
	Caption     string            `json:"caption"`
	Version     string            `json:"version"`
	Build       int               `json:"build"`
	ProductType int               `json:"producttype"`
	Arch        string            `json:"arch"`
	CPU         string            `json:"cpu"`
	Cores       int               `json:"cores"`
	Logical     int               `json:"logical"`
	Load        float64           `json:"load"`
	RAMTotal    float64           `json:"ramtotal"`
	RAMFree     float64           `json:"ramfree"`
	Admin       bool              `json:"admin"`
	Reboot      oneOrMany[string] `json:"reboot"`
	Uptime      float64           `json:"uptime"`
	Disks       oneOrMany[struct {
		Drive string  `json:"drive"`
		Label string  `json:"label"`
		Size  float64 `json:"size"`
		Free  float64 `json:"free"`
	}] `json:"disks"`
	Physical oneOrMany[struct {
		Name   string  `json:"name"`
		Health string  `json:"health"`
		Status string  `json:"status"`
		Media  string  `json:"media"`
		Size   float64 `json:"size"`
	}] `json:"physical"`
	Services oneOrMany[struct {
		Name    string `json:"name"`
		Display string `json:"display"`
		Status  string `json:"status"`
		Start   string `json:"start"`
	}] `json:"services"`
}

// oneOrMany decodes PowerShell output that may be a single object, an array or null.
type oneOrMany[T any] []T

func (o *oneOrMany[T]) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "null" || s == "" {
		*o = nil
		return nil
	}
	if strings.HasPrefix(s, "[") {
		var v []T
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*o = v
		return nil
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*o = []T{v}
	return nil
}

// Collector gathers system information.
type Collector struct{ R sysexec.Runner }

// Collect runs the system diagnostic.
func (c *Collector) Collect(ctx context.Context) (*Info, error) {
	names := make([]string, len(WatchedServices))
	for i, n := range WatchedServices {
		names[i] = sysexec.Quote(n)
	}
	out, err := c.R.PowerShell(ctx, strings.Replace(script, "__SERVICES__", strings.Join(names, ","), 1))
	if errors.Is(err, sysexec.ErrUnsupported) {
		return fallback(), nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(out)
}

// Parse converts the JSON produced by the PowerShell script.
func Parse(out []byte) (*Info, error) {
	var r raw
	if err := json.Unmarshal(trimBOM(out), &r); err != nil {
		return nil, fmt.Errorf("lecture des informations système: %w", err)
	}
	i := &Info{
		Hostname: r.Hostname, OSCaption: strings.TrimSpace(r.Caption), OSVersion: r.Version, Build: r.Build,
		ProductType: r.ProductType, Arch: r.Arch, CPUName: strings.TrimSpace(r.CPU), Cores: r.Cores, LogicalCPUs: r.Logical,
		CPULoad: r.Load, RAMTotalMB: int64(r.RAMTotal / 1024), RAMFreeMB: int64(r.RAMFree / 1024), IsAdmin: r.Admin,
		RebootReasons: r.Reboot, UptimeHours: r.Uptime, Platform: "windows", CollectedAt: time.Now(),
	}
	i.RebootPending = len(i.RebootReasons) > 0
	i.Is64 = strings.Contains(i.Arch, "64")
	i.Edition, i.IsServer, i.Supported = Edition(i.Build, i.ProductType)
	if !i.Is64 {
		i.Supported = false
	}
	for _, d := range r.Disks {
		dk := Disk{Drive: d.Drive, Label: d.Label, SizeGB: gb(d.Size), FreeGB: gb(d.Free)}
		if d.Size > 0 {
			dk.FreePct = 100 * d.Free / d.Size
		}
		i.Disks = append(i.Disks, dk)
	}
	for _, p := range r.Physical {
		i.PhysicalDisks = append(i.PhysicalDisks, PhysicalDisk{Name: p.Name, Health: p.Health, Status: p.Status, Media: p.Media, SizeGB: gb(p.Size)})
	}
	for _, s := range r.Services {
		i.Services = append(i.Services, Service{Name: s.Name, DisplayName: s.Display, Status: s.Status, StartType: s.Start})
	}
	return i, nil
}

func gb(b float64) float64 { return float64(int64(b/1073741824*10)) / 10 }

func trimBOM(b []byte) []byte {
	return []byte(strings.TrimPrefix(strings.TrimSpace(string(b)), "\ufeff"))
}

// Edition maps a build number and product type to a friendly name and support status.
func Edition(build, productType int) (name string, server, supported bool) {
	server = productType == 2 || productType == 3
	if !server {
		switch {
		case build >= 22000:
			return "Windows 11", false, true
		case build >= 10240:
			return "Windows 10", false, true
		default:
			return "Windows (version non prise en charge)", false, false
		}
	}
	switch {
	case build >= 26100:
		return "Windows Server 2025", true, true
	case build >= 20348:
		return "Windows Server 2022", true, true
	case build >= 17763:
		return "Windows Server 2019", true, true
	case build >= 14393:
		return "Windows Server 2016", true, true
	default:
		return "Windows Server (version non prise en charge)", true, false
	}
}

func fallback() *Info {
	h, _ := os.Hostname()
	return &Info{Hostname: h, OSCaption: runtime.GOOS, Edition: runtime.GOOS, Arch: runtime.GOARCH,
		Is64: strings.Contains(runtime.GOARCH, "64"), LogicalCPUs: runtime.NumCPU(), Platform: runtime.GOOS,
		Note: "Plate-forme non Windows : diagnostic système limité (mode développement).", CollectedAt: time.Now()}
}

// Usage is a lightweight resource sample used by the monitoring service.
type Usage struct {
	CPU       float64 `json:"cpu"`
	RAMPct    float64 `json:"ram_pct"`
	DiskPct   float64 `json:"disk_pct"` // used % of the system drive
	DiskFreeG float64 `json:"disk_free_gb"`
}

const usageScript = `$os=Get-CimInstance Win32_OperatingSystem;$d=Get-CimInstance Win32_LogicalDisk -Filter ("DeviceID='"+$env:SystemDrive+"'");
@{cpu=[double](Get-CimInstance Win32_Processor|Measure-Object LoadPercentage -Average).Average;total=[double]$os.TotalVisibleMemorySize;free=[double]$os.FreePhysicalMemory;dsize=[double]$d.Size;dfree=[double]$d.FreeSpace}|ConvertTo-Json -Compress`

// SampleUsage returns CPU/RAM/disk usage.
func (c *Collector) SampleUsage(ctx context.Context) (*Usage, error) {
	out, err := c.R.PowerShell(ctx, usageScript)
	if err != nil {
		return nil, err
	}
	var v struct{ CPU, Total, Free, Dsize, Dfree float64 }
	if err := json.Unmarshal(trimBOM(out), &v); err != nil {
		return nil, err
	}
	u := &Usage{CPU: v.CPU, DiskFreeG: gb(v.Dfree)}
	if v.Total > 0 {
		u.RAMPct = 100 * (v.Total - v.Free) / v.Total
	}
	if v.Dsize > 0 {
		u.DiskPct = 100 * (v.Dsize - v.Dfree) / v.Dsize
	}
	return u, nil
}

// StartService starts a Windows service and sets it to start automatically.
func (c *Collector) StartService(ctx context.Context, name string, automatic bool) error {
	if err := sysexec.SafeName(name); err != nil {
		return err
	}
	s := "Start-Service -Name " + sysexec.Quote(name)
	if automatic {
		s = "Set-Service -Name " + sysexec.Quote(name) + " -StartupType Automatic;" + s
	}
	_, err := c.R.PowerShell(ctx, s)
	return err
}

// ServiceStatus returns the status of a service ("" if absent).
func (c *Collector) ServiceStatus(ctx context.Context, name string) (string, error) {
	if err := sysexec.SafeName(name); err != nil {
		return "", err
	}
	out, err := c.R.PowerShell(ctx, "$s=Get-Service -Name "+sysexec.Quote(name)+" -ErrorAction SilentlyContinue; if($s){[string]$s.Status}")
	return strings.TrimSpace(string(out)), err
}

// EventCounts is the number of recent critical system events and failed logons.
type EventCounts struct {
	SystemErrors int `json:"system_errors"`
	FailedLogons int `json:"failed_logons"`
}

// RecentEvents counts System log errors and failed logons (4625) since t.
func (c *Collector) RecentEvents(ctx context.Context, since time.Time) (*EventCounts, error) {
	st := since.Format("2006-01-02T15:04:05")
	s := `$t=[datetime]'` + st + `';$e=0;$f=0
try { $e=@(Get-WinEvent -FilterHashtable @{LogName='System';Level=1,2;StartTime=$t} -ErrorAction Stop).Count } catch {}
try { $f=@(Get-WinEvent -FilterHashtable @{LogName='Security';Id=4625;StartTime=$t} -ErrorAction Stop).Count } catch {}
@{e=$e;f=$f}|ConvertTo-Json -Compress`
	out, err := c.R.PowerShell(ctx, s)
	if err != nil {
		return nil, err
	}
	var v struct{ E, F int }
	if err := json.Unmarshal(trimBOM(out), &v); err != nil {
		return nil, err
	}
	return &EventCounts{SystemErrors: v.E, FailedLogons: v.F}, nil
}

// CreateRestorePoint creates a System Restore point (Windows client editions only).
func (c *Collector) CreateRestorePoint(ctx context.Context, desc string) error {
	_, err := c.R.PowerShell(ctx, "Checkpoint-Computer -Description "+sysexec.Quote(desc)+" -RestorePointType MODIFY_SETTINGS")
	return err
}
