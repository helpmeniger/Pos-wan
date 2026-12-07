// Package ipx classifies IP addresses (public, private, CGNAT, ...).
package ipx

import (
	"net/netip"
)

// Class is the category of an IP address.
type Class string

const (
	ClassPublic    Class = "public"
	ClassPrivate   Class = "private" // RFC1918 / ULA
	ClassCGNAT     Class = "cgnat"   // RFC6598 100.64.0.0/10 (shared address space)
	ClassLoopback  Class = "loopback"
	ClassLinkLocal Class = "link-local"
	ClassReserved  Class = "reserved"
	ClassInvalid   Class = "invalid"
)

var (
	cgnat      = netip.MustParsePrefix("100.64.0.0/10")
	reservedV4 = []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/8"),
		netip.MustParsePrefix("192.0.0.0/24"),
		netip.MustParsePrefix("192.0.2.0/24"),
		netip.MustParsePrefix("198.18.0.0/15"),
		netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("203.0.113.0/24"),
		netip.MustParsePrefix("224.0.0.0/4"),
		netip.MustParsePrefix("240.0.0.0/4"),
	}
	reservedV6 = []netip.Prefix{
		netip.MustParsePrefix("2001:db8::/32"),
		netip.MustParsePrefix("ff00::/8"),
		netip.MustParsePrefix("::/128"),
		netip.MustParsePrefix("64:ff9b::/96"),
	}
)

// Classify returns the class of the given textual IP.
func Classify(s string) Class {
	a, err := netip.ParseAddr(s)
	if err != nil {
		return ClassInvalid
	}
	return ClassifyAddr(a)
}

// ClassifyAddr returns the class of an address.
func ClassifyAddr(a netip.Addr) Class {
	a = a.Unmap()
	switch {
	case !a.IsValid():
		return ClassInvalid
	case a.IsLoopback():
		return ClassLoopback
	case a.IsLinkLocalUnicast() || a.IsLinkLocalMulticast():
		return ClassLinkLocal
	case a.Is4() && cgnat.Contains(a):
		return ClassCGNAT
	case a.IsPrivate():
		return ClassPrivate
	}
	list := reservedV4
	if a.Is6() {
		list = reservedV6
	}
	for _, p := range list {
		if p.Contains(a) {
			return ClassReserved
		}
	}
	if a.IsUnspecified() || a.IsMulticast() {
		return ClassReserved
	}
	return ClassPublic
}

// IsPublic reports whether s is a globally routable address.
func IsPublic(s string) bool { return Classify(s) == ClassPublic }

// Is4 reports whether s is an IPv4 address.
func Is4(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Unmap().Is4()
}

// Is6 reports whether s is an IPv6 (non mapped) address.
func Is6(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Is6() && !a.Is4In6()
}

// Describe returns a human readable French description of the class.
func Describe(c Class) string {
	switch c {
	case ClassPublic:
		return "adresse publique routable sur Internet"
	case ClassPrivate:
		return "adresse privée (réseau local, non routable sur Internet)"
	case ClassCGNAT:
		return "adresse partagée par l'opérateur (CGNAT, RFC 6598)"
	case ClassLoopback:
		return "adresse de bouclage locale"
	case ClassLinkLocal:
		return "adresse lien-local (pas de configuration DHCP valide)"
	case ClassReserved:
		return "adresse réservée / non routable"
	default:
		return "adresse invalide"
	}
}
