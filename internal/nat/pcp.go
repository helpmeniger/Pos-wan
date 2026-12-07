package nat

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"
)

// PCP (RFC 6887) minimal client: ANNOUNCE and MAP opcodes.

const (
	pcpPort      = 5351
	pcpVersion   = 2
	opAnnounce   = 0
	opMap        = 1
	pcpHeaderLen = 24
	pcpMapLen    = 36
)

// PCPResultError is a non-zero PCP result code.
type PCPResultError struct{ Code byte }

func (e PCPResultError) Error() string {
	names := map[byte]string{1: "UNSUPP_VERSION", 2: "NOT_AUTHORIZED", 3: "MALFORMED_REQUEST", 4: "UNSUPP_OPCODE",
		5: "UNSUPP_OPTION", 6: "MALFORMED_OPTION", 7: "NETWORK_FAILURE", 8: "NO_RESOURCES", 9: "UNSUPP_PROTOCOL",
		10: "USER_EX_QUOTA", 11: "CANNOT_PROVIDE_EXTERNAL", 12: "ADDRESS_MISMATCH", 13: "EXCESSIVE_REMOTE_PEERS"}
	return fmt.Sprintf("PCP: code résultat %d (%s)", e.Code, names[e.Code])
}

// PCPMapResult is the answer to a MAP request.
type PCPMapResult struct {
	Lifetime     uint32
	Epoch        uint32
	ExternalPort uint16
	ExternalIP   string
}

func ipTo16(ip string) [16]byte {
	var out [16]byte
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return out
	}
	if a.Is4() {
		a = netip.AddrFrom16(a.As16())
	}
	return a.As16()
}

// EncodePCPMap builds a MAP request.
func EncodePCPMap(clientIP string, nonce [12]byte, proto byte, internalPort, suggestedExt uint16, lifetime uint32) []byte {
	b := make([]byte, pcpHeaderLen+pcpMapLen)
	b[0] = pcpVersion
	b[1] = opMap
	binary.BigEndian.PutUint32(b[4:8], lifetime)
	cip := ipTo16(clientIP)
	copy(b[8:24], cip[:])
	m := b[24:]
	copy(m[0:12], nonce[:])
	m[12] = proto
	binary.BigEndian.PutUint16(m[16:18], internalPort)
	binary.BigEndian.PutUint16(m[18:20], suggestedExt)
	// suggested external IP: all zeros IPv4-mapped (::ffff:0.0.0.0)
	m[30], m[31] = 0xff, 0xff
	return b
}

// EncodePCPAnnounce builds an ANNOUNCE request.
func EncodePCPAnnounce(clientIP string) []byte {
	b := make([]byte, pcpHeaderLen)
	b[0] = pcpVersion
	b[1] = opAnnounce
	cip := ipTo16(clientIP)
	copy(b[8:24], cip[:])
	return b
}

// DecodePCPResponse parses a response; for MAP responses it checks the nonce.
func DecodePCPResponse(b []byte, op byte, nonce *[12]byte) (*PCPMapResult, error) {
	if len(b) < pcpHeaderLen {
		return nil, errors.New("PCP: réponse trop courte")
	}
	if b[0] != pcpVersion {
		return nil, fmt.Errorf("PCP: version %d non prise en charge", b[0])
	}
	if b[1] != op|0x80 {
		return nil, errors.New("PCP: opcode de réponse inattendu")
	}
	if b[3] != 0 {
		return nil, PCPResultError{b[3]}
	}
	r := &PCPMapResult{Lifetime: binary.BigEndian.Uint32(b[4:8]), Epoch: binary.BigEndian.Uint32(b[8:12])}
	if op != opMap {
		return r, nil
	}
	if len(b) < pcpHeaderLen+pcpMapLen {
		return nil, errors.New("PCP: réponse MAP trop courte")
	}
	m := b[24:]
	if nonce != nil && string(m[0:12]) != string(nonce[:]) {
		return nil, errors.New("PCP: nonce invalide")
	}
	r.ExternalPort = binary.BigEndian.Uint16(m[18:20])
	var a16 [16]byte
	copy(a16[:], m[20:36])
	r.ExternalIP = netip.AddrFrom16(a16).Unmap().String()
	return r, nil
}

// PCPClient talks to the PCP server of the gateway.
type PCPClient struct {
	Gateway  string
	ClientIP string
	Timeout  time.Duration
}

func (c *PCPClient) exchange(ctx context.Context, req []byte, op byte, nonce *[12]byte) (*PCPMapResult, error) {
	conn, err := net.Dial("udp", net.JoinHostPort(c.Gateway, fmt.Sprint(pcpPort)))
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 3 * time.Second
	}
	deadline := time.Now().Add(timeout)
	wait := 250 * time.Millisecond
	buf := make([]byte, 1100)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if _, err := conn.Write(req); err != nil {
			return nil, err
		}
		conn.SetReadDeadline(time.Now().Add(wait))
		n, err := conn.Read(buf)
		if err == nil {
			return DecodePCPResponse(buf[:n], op, nonce)
		}
		if ne, ok := err.(net.Error); !ok || !ne.Timeout() {
			return nil, err
		}
		wait *= 2
	}
	return nil, errors.New("PCP: aucune réponse de la passerelle")
}

// Announce checks whether the gateway supports PCP.
func (c *PCPClient) Announce(ctx context.Context) error {
	_, err := c.exchange(ctx, EncodePCPAnnounce(c.ClientIP), opAnnounce, nil)
	return err
}

// Map requests a TCP mapping. lifetime 0 deletes it.
func (c *PCPClient) Map(ctx context.Context, internalPort, externalPort int, lifetime uint32) (*PCPMapResult, error) {
	var nonce [12]byte
	// Deterministic nonce per internal port so that a later delete matches the mapping.
	copy(nonce[:], fmt.Sprintf("MARWA%07d", internalPort))
	if internalPort == 0 {
		rand.Read(nonce[:])
	}
	return c.exchange(ctx, EncodePCPMap(c.ClientIP, nonce, 6, uint16(internalPort), uint16(externalPort), lifetime), opMap, &nonce)
}
