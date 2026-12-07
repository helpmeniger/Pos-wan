//go:build windows

package secrets

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

// DPAPIProtector uses Windows DPAPI with machine scope (usable by the service and elevated administrators).
type DPAPIProtector struct{}

// Default returns the platform protector.
func Default(_ string) (Protector, error) { return DPAPIProtector{}, nil }

// Name implements Protector.
func (DPAPIProtector) Name() string { return "Windows DPAPI (machine)" }

var entropy = []byte("MARWA-SERVER-MANAGER-v1")

func blob(b []byte) *windows.DataBlob {
	if len(b) == 0 {
		return &windows.DataBlob{}
	}
	return &windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
}

func out(b *windows.DataBlob) []byte {
	res := make([]byte, b.Size)
	copy(res, unsafe.Slice(b.Data, b.Size))
	windows.LocalFree(windows.Handle(unsafe.Pointer(b.Data)))
	return res
}

// Protect implements Protector.
func (DPAPIProtector) Protect(p []byte) ([]byte, error) {
	if len(p) == 0 {
		return nil, errors.New("secret vide")
	}
	var o windows.DataBlob
	err := windows.CryptProtectData(blob(p), nil, blob(entropy), 0, nil, windows.CRYPTPROTECT_LOCAL_MACHINE|windows.CRYPTPROTECT_UI_FORBIDDEN, &o)
	if err != nil {
		return nil, err
	}
	return out(&o), nil
}

// Unprotect implements Protector.
func (DPAPIProtector) Unprotect(c []byte) ([]byte, error) {
	if len(c) == 0 {
		return nil, errors.New("secret vide")
	}
	var o windows.DataBlob
	if err := windows.CryptUnprotectData(blob(c), nil, blob(entropy), 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &o); err != nil {
		return nil, err
	}
	return out(&o), nil
}
