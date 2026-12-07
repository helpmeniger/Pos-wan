package certs

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"
)

// pki returns a CA pool and a leaf certificate signed by it.
func pki(t *testing.T, names []string, nb, na time.Time) (*x509.CertPool, *x509.Certificate) {
	t.Helper()
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	caTpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test CA"}, NotBefore: nb.Add(-time.Hour), NotAfter: na.Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, _ := x509.CreateCertificate(rand.Reader, caTpl, caTpl, &caKey.PublicKey, caKey)
	ca, _ := x509.ParseCertificate(caDER)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: names[0]}, DNSNames: names, NotBefore: nb, NotAfter: na,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, KeyUsage: x509.KeyUsageDigitalSignature}
	der, err := x509.CreateCertificate(rand.Reader, tpl, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	leaf, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	return pool, leaf
}

func TestAnalyze(t *testing.T) {
	now := time.Now()
	pool, leaf := pki(t, []string{"pos.example.com"}, now.Add(-24*time.Hour), now.Add(80*24*time.Hour))
	check := func(host string, roots *x509.CertPool, at time.Time, want string) {
		t.Helper()
		in := &Info{Host: host}
		Analyze(in, []*x509.Certificate{leaf}, roots, at)
		if in.Status != want {
			t.Errorf("%s : statut %s, attendu %s (%s)", host, in.Status, want, in.TrustError)
		}
		if Describe(in) == "" {
			t.Error("description vide")
		}
	}
	check("pos.example.com", pool, now, "valid")
	check("pos.example.com", x509.NewCertPool(), now, "untrusted") // self-signed / unknown CA
	check("autre.example.com", pool, now, "mismatch")
	check("pos.example.com", pool, now.Add(70*24*time.Hour), "expiring")
	check("pos.example.com", pool, now.Add(90*24*time.Hour), "expired")
}
