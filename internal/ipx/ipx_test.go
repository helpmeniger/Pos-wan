package ipx

import "testing"

func TestClassify(t *testing.T) {
	for ip, want := range map[string]Class{
		"8.8.8.8": ClassPublic, "203.0.113.4": ClassReserved, "192.168.1.10": ClassPrivate, "10.0.0.1": ClassPrivate,
		"172.16.5.4": ClassPrivate, "100.64.0.1": ClassCGNAT, "100.127.255.254": ClassCGNAT, "100.128.0.1": ClassPublic,
		"127.0.0.1": ClassLoopback, "169.254.3.3": ClassLinkLocal, "fe80::1": ClassLinkLocal, "2a01:cb00::1": ClassPublic,
		"fd00::1": ClassPrivate, "nimporte": ClassInvalid, "::1": ClassLoopback,
	} {
		if got := Classify(ip); got != want {
			t.Errorf("Classify(%s)=%s, attendu %s", ip, got, want)
		}
	}
	if !IsPublic("1.1.1.1") || IsPublic("100.64.1.1") || !Is4("1.2.3.4") || !Is6("2001:db8::1") {
		t.Fatal("helpers")
	}
}
