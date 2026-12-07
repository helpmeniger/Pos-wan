// Package service hosts the engine as a Windows service and manages its registration
// (automatic start, recovery actions). Outside Windows every function returns ErrUnsupported
// except Run, which is never used there.
package service

import (
	"context"
	"errors"
)

// Name is the Windows service name.
const Name = "MarwaServerManager"

// DisplayName is the user visible service name.
const DisplayName = "MARWA Server Manager"

// Description is shown in services.msc.
const Description = "Moteur MARWA SERVER MANAGER : reverse proxy HTTPS, surveillance, DNS dynamique, certificats et console d'administration locale."

// ErrUnsupported is returned outside Windows.
var ErrUnsupported = errors.New("service Windows indisponible sur ce système")

// Handler runs until ctx is cancelled.
type Handler func(ctx context.Context) error
