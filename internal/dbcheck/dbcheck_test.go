package dbcheck

import (
	"context"
	"net"
	"testing"
	"time"
)

// fakeMySQL serves one packet then closes.
func fakeMySQL(t *testing.T, payload []byte) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			if payload != nil {
				n := len(payload)
				c.Write(append([]byte{byte(n), byte(n >> 8), byte(n >> 16), 0}, payload...))
			}
			time.Sleep(50 * time.Millisecond)
			c.Close()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestMySQLRunning(t *testing.T) {
	p := fakeMySQL(t, append([]byte{10}, []byte("10.11.6-MariaDB\x00rest")...))
	r := CheckMySQL(context.Background(), "127.0.0.1", p, 2*time.Second)
	if !r.Reachable || r.Flavor != "MariaDB" || r.Version != "10.11.6-MariaDB" || r.Error != "" {
		t.Fatalf("%+v", r)
	}
}

func TestMySQLRefusesHost(t *testing.T) {
	pkt := []byte{0xff, 0x6a, 0x04}
	pkt = append(pkt, []byte("Host '10.0.0.5' is not allowed to connect")...)
	r := CheckMySQL(context.Background(), "127.0.0.1", fakeMySQL(t, pkt), 2*time.Second)
	if !r.Reachable || r.ErrorCode != 1130 || r.Error == "" {
		t.Fatalf("%+v", r)
	}
}

func TestMySQLStopped(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	p := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	r := CheckMySQL(context.Background(), "127.0.0.1", p, time.Second)
	if r.Reachable || r.Error == "" {
		t.Fatalf("%+v", r)
	}
}

func TestNotMySQL(t *testing.T) {
	r := CheckMySQL(context.Background(), "127.0.0.1", fakeMySQL(t, []byte("HTTP/1.1 400")), time.Second)
	if r.Reachable {
		t.Fatalf("un autre service ne doit pas être pris pour MySQL : %+v", r)
	}
}
