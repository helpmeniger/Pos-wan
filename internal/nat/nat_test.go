package nat

import (
	"encoding/binary"
	"testing"
)

func TestClassifyMatrix(t *testing.T) {
	cases := []struct {
		name, local, wan, pub string
		hops                  []string
		want                  Type
	}{
		{"pas d'internet", "192.168.1.20", "", "", nil, TypeUnknown},
		{"IP publique directe", "203.0.113.5", "", "203.0.113.5", nil, TypeDirect},
		{"NAT simple", "192.168.1.20", "203.0.113.5", "203.0.113.5", nil, TypeNAT},
		{"CGNAT WAN 100.64/10", "192.168.1.20", "100.70.1.2", "203.0.113.5", nil, TypeCGNAT},
		{"double NAT", "192.168.1.20", "192.168.0.2", "203.0.113.5", nil, TypeDoubleNAT},
		{"WAN publique différente", "192.168.1.20", "198.51.100.9", "203.0.113.5", nil, TypeCGNAT},
		{"traceroute CGNAT", "192.168.1.20", "", "203.0.113.5", []string{"192.168.1.1", "100.64.0.1", "203.0.113.1"}, TypeCGNAT},
		{"traceroute double NAT", "192.168.1.20", "", "203.0.113.5", []string{"192.168.1.1", "192.168.0.1", "203.0.113.1"}, TypeDoubleNAT},
		{"traceroute NAT simple", "192.168.1.20", "", "203.0.113.5", []string{"192.168.1.1", "80.10.20.1"}, TypeNAT},
		{"indéterminé", "192.168.1.20", "", "203.0.113.5", nil, TypeUnknown},
	}
	for _, c := range cases {
		a := Classify(c.local, c.wan, c.pub, c.hops)
		if a.Type != c.want {
			t.Errorf("%s : %s, attendu %s (%s)", c.name, a.Type, c.want, a.Explanation)
		}
		if a.Explanation == "" {
			t.Errorf("%s : explication vide", c.name)
		}
	}
}

func TestParseTracert(t *testing.T) {
	out := `
Détermination de l'itinéraire vers 1.1.1.1 avec un maximum de 30 sauts.

  1    <1 ms    <1 ms    <1 ms  192.168.1.1
  2     8 ms     7 ms     8 ms  100.64.12.1
  3     *        *        *     Délai d'attente de la demande dépassé.
  4    10 ms     9 ms     9 ms  1.1.1.1

Itinéraire déterminé.`
	h := ParseTracert(out)
	if len(h) < 3 || h[0] != "192.168.1.1" || h[1] != "100.64.12.1" {
		t.Fatalf("sauts : %v", h)
	}
}

func TestPCPEncodeDecode(t *testing.T) {
	var nonce [12]byte
	copy(nonce[:], "abcdefghijkl")
	req := EncodePCPMap("192.168.1.20", nonce, 6, 8443, 443, 3600)
	if len(req) != 60 || req[0] != 2 || req[1] != 1 || binary.BigEndian.Uint32(req[4:8]) != 3600 {
		t.Fatalf("requête MAP invalide : % x", req[:8])
	}
	if req[18] != 0xff || req[19] != 0xff || req[20] != 192 || req[23] != 20 {
		t.Fatalf("adresse client IPv4-mappée invalide : % x", req[8:24])
	}
	if binary.BigEndian.Uint16(req[24+16:]) != 8443 || binary.BigEndian.Uint16(req[24+18:]) != 443 {
		t.Fatal("ports invalides")
	}
	// build a response
	resp := make([]byte, 60)
	copy(resp, req)
	resp[1] = 1 | 0x80
	resp[3] = 0
	binary.BigEndian.PutUint32(resp[4:8], 3600)
	copy(resp[24+20:], []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 203, 0, 113, 5})
	r, err := DecodePCPResponse(resp, 1, &nonce)
	if err != nil {
		t.Fatal(err)
	}
	if r.ExternalPort != 443 || r.ExternalIP != "203.0.113.5" || r.Lifetime != 3600 {
		t.Fatalf("réponse décodée : %+v", r)
	}
	bad := nonce
	bad[0] = 'z'
	if _, err := DecodePCPResponse(resp, 1, &bad); err == nil {
		t.Fatal("nonce invalide accepté")
	}
	resp[3] = 2 // NOT_AUTHORIZED
	if _, err := DecodePCPResponse(resp, 1, &nonce); err == nil {
		t.Fatal("code d'erreur PCP ignoré")
	}
}

func TestManualInstructions(t *testing.T) {
	steps := ManualInstructions(&RouterInfo{Gateway: "192.168.1.1"}, "192.168.1.20", []Mapping{{ExternalPort: 443, InternalPort: 8443, Description: "HTTPS"}})
	joined := ""
	for _, s := range steps {
		joined += s + "\n"
	}
	for _, want := range []string{"http://192.168.1.1/", "port externe 443", "192.168.1.20", "port interne 8443"} {
		if !contains(joined, want) {
			t.Errorf("instruction manquante %q dans :\n%s", want, joined)
		}
	}
	if s := ManualInstructions(&RouterInfo{}, "192.168.1.20", nil); contains(s[0], "http:///") {
		t.Errorf("URL vide : %s", s[0])
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
