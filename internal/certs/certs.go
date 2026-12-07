// Package certs inspects TLS certificates served for published host names:
// validity period, issuer, name match, chain trust and TLS version.
package certs

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"strings"
	"time"
)

// Info is the result of a certificate inspection.
type Info struct {
	Host        string    `json:"host"`
	Address     string    `json:"address"`
	Present     bool      `json:"present"`
	Issuer      string    `json:"issuer"`
	Subject     string    `json:"subject"`
	DNSNames    []string  `json:"dns_names"`
	NotBefore   time.Time `json:"not_before"`
	NotAfter    time.Time `json:"not_after"`
	DaysLeft    int       `json:"days_left"`
	NameMatch   bool      `json:"name_match"`
	Trusted     bool      `json:"trusted"`
	TrustError  string    `json:"trust_error,omitempty"`
	TLSVersion  string    `json:"tls_version"`
	Status      string    `json:"status"` // valid, expiring, expired, mismatch, untrusted, missing
	Error       string    `json:"error,omitempty"`
	CheckedAt   time.Time `json:"checked_at"`
}

// Inspect connects to addr (host:port) with SNI=host and analyses the certificate.
func Inspect(ctx context.Context, addr, host string, roots *x509.CertPool) *Info {
	in := &Info{Host: host, Address: addr, CheckedAt: time.Now()}
	d := &net.Dialer{Timeout: 6 * time.Second}
	conn, err := tls.DialWithDialer(d, "tcp", addr, &tls.Config{ServerName: host, InsecureSkipVerify: true, MinVersion: tls.VersionTLS10}) // verification done below
	if err != nil {
		in.Status, in.Error = "missing", err.Error()
		return in
	}
	defer conn.Close()
	st := conn.ConnectionState()
	in.TLSVersion = tls.VersionName(st.Version)
	if len(st.PeerCertificates) == 0 {
		in.Status, in.Error = "missing", "aucun certificat présenté"
		return in
	}
	Analyze(in, st.PeerCertificates, roots, time.Now())
	return in
}

// Analyze fills in from a certificate chain.
func Analyze(in *Info, chain []*x509.Certificate, roots *x509.CertPool, now time.Time) {
	leaf := chain[0]
	in.Present = true
	in.Issuer = leaf.Issuer.CommonName
	if len(leaf.Issuer.Organization) > 0 {
		in.Issuer = strings.TrimSpace(leaf.Issuer.Organization[0] + " " + leaf.Issuer.CommonName)
	}
	in.Subject, in.DNSNames = leaf.Subject.CommonName, leaf.DNSNames
	in.NotBefore, in.NotAfter = leaf.NotBefore, leaf.NotAfter
	in.DaysLeft = int(leaf.NotAfter.Sub(now).Hours() / 24)
	in.NameMatch = leaf.VerifyHostname(in.Host) == nil
	inter := x509.NewCertPool()
	for _, c := range chain[1:] {
		inter.AddCert(c)
	}
	_, err := leaf.Verify(x509.VerifyOptions{DNSName: in.Host, Roots: roots, Intermediates: inter, CurrentTime: now})
	in.Trusted = err == nil
	if err != nil {
		in.TrustError = err.Error()
	}
	switch {
	case now.After(leaf.NotAfter):
		in.Status = "expired"
	case !in.NameMatch:
		in.Status = "mismatch"
	case !in.Trusted:
		in.Status = "untrusted"
	case in.DaysLeft < 14:
		in.Status = "expiring"
	default:
		in.Status = "valid"
	}
}

// Describe returns a French description of the status.
func Describe(in *Info) string {
	switch in.Status {
	case "valid":
		return fmt.Sprintf("Certificat valide (%s), expire dans %d jours.", in.Issuer, in.DaysLeft)
	case "expiring":
		return fmt.Sprintf("Le certificat expire dans %d jours : le renouvellement automatique n'a pas encore abouti.", in.DaysLeft)
	case "expired":
		return fmt.Sprintf("Le certificat a expiré le %s.", in.NotAfter.Format("02/01/2006"))
	case "mismatch":
		return fmt.Sprintf("Le certificat présenté (%s) ne correspond pas au nom %s.", strings.Join(in.DNSNames, ", "), in.Host)
	case "untrusted":
		return "Certificat non reconnu par les navigateurs : " + in.TrustError
	}
	return "Aucun certificat HTTPS n'a pu être obtenu : " + in.Error
}
