//go:build !windows

package service

import (
	"os"
	"os/exec"
)

// IsService is always false outside Windows.
func IsService() bool { return false }

// Run is unsupported outside Windows.
func Run(Handler) error { return ErrUnsupported }

// Install is unsupported outside Windows.
func Install(string, ...string) error { return ErrUnsupported }

// Uninstall is unsupported outside Windows.
func Uninstall() error { return ErrUnsupported }

// Start is unsupported outside Windows.
func Start() error { return ErrUnsupported }

// Stop is unsupported outside Windows.
func Stop() error { return ErrUnsupported }

// Status returns "unsupported".
func Status() string { return "unsupported" }

// IsAdmin reports whether the process runs as root.
func IsAdmin() bool { return os.Geteuid() == 0 }

// Elevate is unsupported outside Windows.
func Elevate(...string) error { return ErrUnsupported }

// OpenURL opens url with xdg-open when available.
func OpenURL(url string) error { return exec.Command("xdg-open", url).Start() }
