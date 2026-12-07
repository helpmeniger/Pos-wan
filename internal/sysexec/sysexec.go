// Package sysexec runs system commands (PowerShell, netsh, ...) in a controlled way.
// Every invocation is recorded through an optional audit hook.
package sysexec

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// ErrUnsupported is returned when the operation requires Windows.
var ErrUnsupported = errors.New("opération disponible uniquement sous Windows")

// Runner executes commands.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
	PowerShell(ctx context.Context, script string) ([]byte, error)
}

// AuditFunc receives every executed command and its outcome.
type AuditFunc func(cmd string, dur time.Duration, err error)

// OSRunner runs real commands on the host.
type OSRunner struct {
	Timeout time.Duration
	Audit   AuditFunc
}

// NewOSRunner returns a runner with a sane default timeout.
func NewOSRunner(audit AuditFunc) *OSRunner {
	return &OSRunner{Timeout: 90 * time.Second, Audit: audit}
}

// Run executes a binary with arguments.
func (r *OSRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	if r.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, r.Timeout)
		defer cancel()
	}
	start := time.Now()
	cmd := exec.CommandContext(ctx, name, args...)
	hideWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if len(msg) > 2000 {
			msg = msg[:2000]
		}
		err = fmt.Errorf("%s: %w: %s", name, err, msg)
	}
	if r.Audit != nil {
		r.Audit(summarize(name, args), time.Since(start), err)
	}
	return stdout.Bytes(), err
}

// PowerShell executes a script with Windows PowerShell 5.1 (present on all supported versions).
func (r *OSRunner) PowerShell(ctx context.Context, script string) ([]byte, error) {
	if runtime.GOOS != "windows" {
		return nil, ErrUnsupported
	}
	full := "$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue';" +
		"[Console]::OutputEncoding=[Text.Encoding]::UTF8;" + script
	return r.Run(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", full)
}

func summarize(name string, args []string) string {
	s := name + " " + strings.Join(args, " ")
	if i := strings.Index(s, "-Command "); i >= 0 {
		s = name + " -Command " + firstLine(s[i+9:])
	}
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}

func firstLine(s string) string {
	s = strings.TrimPrefix(s, "$ErrorActionPreference='Stop';$ProgressPreference='SilentlyContinue';[Console]::OutputEncoding=[Text.Encoding]::UTF8;")
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// Quote escapes a value as a PowerShell single-quoted literal.
func Quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

var safeName = regexp.MustCompile(`^[A-Za-z0-9 _.\-()$]{1,128}$`)

// SafeName validates identifiers (service names, rule names) before using them in scripts.
func SafeName(s string) error {
	if !safeName.MatchString(s) {
		return fmt.Errorf("identifiant non autorisé: %q", s)
	}
	return nil
}

// Fake is a scripted runner used by tests. Responses are matched by substring.
type Fake struct {
	mu        sync.Mutex
	Responses []FakeResponse
	Calls     []string
}

// FakeResponse is returned when Match is found in the command/script.
type FakeResponse struct {
	Match  string
	Output string
	Err    error
}

// On registers a response.
func (f *Fake) On(match, output string, err error) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Responses = append(f.Responses, FakeResponse{match, output, err})
	return f
}

func (f *Fake) answer(s string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, s)
	for _, r := range f.Responses {
		if strings.Contains(s, r.Match) {
			return []byte(r.Output), r.Err
		}
	}
	return nil, fmt.Errorf("fake: aucune réponse pour %q", firstLine(s))
}

// Run implements Runner.
func (f *Fake) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	return f.answer(name + " " + strings.Join(args, " "))
}

// PowerShell implements Runner.
func (f *Fake) PowerShell(_ context.Context, script string) ([]byte, error) { return f.answer(script) }

// Called reports whether a call containing s was made.
func (f *Fake) Called(s string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.Calls {
		if strings.Contains(c, s) {
			return true
		}
	}
	return false
}
