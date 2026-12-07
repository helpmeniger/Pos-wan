// Package dbcheck verifies database servers without credentials and without touching data:
// it reads the MySQL/MariaDB handshake (or error packet) sent by the server on connection.
package dbcheck

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// Result is the outcome of a database check.
type Result struct {
	Kind       string  `json:"kind"`
	Host       string  `json:"host"`
	Port       int     `json:"port"`
	Reachable  bool    `json:"reachable"`
	Version    string  `json:"version"`
	Flavor     string  `json:"flavor"`
	ErrorCode  int     `json:"error_code"`
	Error      string  `json:"error"`
	LatencyMs  float64 `json:"latency_ms"`
}

// CheckMySQL connects and parses the initial handshake packet.
func CheckMySQL(ctx context.Context, host string, port int, timeout time.Duration) *Result {
	r := &Result{Kind: "mysql", Host: host, Port: port}
	d := net.Dialer{Timeout: timeout}
	s := time.Now()
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, fmt.Sprint(port)))
	if err != nil {
		r.Error = fmt.Sprintf("connexion impossible: %v", err)
		return r
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(timeout))
	hdr := make([]byte, 4)
	if _, err := io.ReadFull(c, hdr); err != nil {
		r.Error = fmt.Sprintf("aucune réponse du serveur de base de données: %v", err)
		return r
	}
	n := int(hdr[0]) | int(hdr[1])<<8 | int(hdr[2])<<16
	if n <= 0 || n > 1<<16 {
		r.Error = "réponse inattendue : ce port n'est pas un serveur MySQL/MariaDB"
		return r
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(c, body); err != nil {
		r.Error = "paquet de bienvenue incomplet"
		return r
	}
	r.LatencyMs = float64(time.Since(s).Microseconds()) / 1000
	if err := parseHandshake(body, r); err != nil {
		r.Error = err.Error()
		return r
	}
	return r
}

func parseHandshake(body []byte, r *Result) error {
	switch body[0] {
	case 0xff: // error packet: 0xff, code(2), [#sqlstate], message
		if len(body) >= 3 {
			r.ErrorCode = int(binary.LittleEndian.Uint16(body[1:3]))
		}
		msg := body[3:]
		if len(msg) > 0 && msg[0] == '#' && len(msg) >= 6 {
			msg = msg[6:]
		}
		r.Reachable = true // the server answers but refuses us
		r.Error = fmt.Sprintf("le serveur refuse la connexion (code %d) : %s", r.ErrorCode, strings.TrimSpace(string(msg)))
		if r.ErrorCode == 1130 {
			r.Error += " — l'hôte n'est pas autorisé à se connecter"
		}
		if r.ErrorCode == 1040 {
			r.Error += " — trop de connexions"
		}
		return nil
	case 10: // protocol v10
		end := bytes.IndexByte(body[1:], 0)
		if end < 0 {
			return errors.New("version du serveur illisible")
		}
		r.Reachable = true
		r.Version = string(body[1 : 1+end])
		r.Flavor = "MySQL"
		if strings.Contains(strings.ToLower(r.Version), "mariadb") {
			r.Flavor = "MariaDB"
		}
		return nil
	}
	return errors.New("protocole inconnu : ce port n'est pas un serveur MySQL/MariaDB")
}

// CheckTCP verifies that a generic database port is open.
func CheckTCP(ctx context.Context, kind, host string, port int, timeout time.Duration) *Result {
	r := &Result{Kind: kind, Host: host, Port: port}
	d := net.Dialer{Timeout: timeout}
	s := time.Now()
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, fmt.Sprint(port)))
	if err != nil {
		r.Error = fmt.Sprintf("connexion impossible: %v", err)
		return r
	}
	c.Close()
	r.Reachable, r.LatencyMs = true, float64(time.Since(s).Microseconds())/1000
	return r
}

// Check dispatches on database kind.
func Check(ctx context.Context, kind, host string, port int) *Result {
	if host == "" || host == "localhost" {
		host = "127.0.0.1"
	}
	switch strings.ToLower(kind) {
	case "mysql", "mariadb":
		if port == 0 {
			port = 3306
		}
		return CheckMySQL(ctx, host, port, 4*time.Second)
	case "pgsql", "postgresql", "postgres":
		if port == 0 {
			port = 5432
		}
		return CheckTCP(ctx, "postgresql", host, port, 4*time.Second)
	case "sqlsrv", "sqlserver", "mssql":
		if port == 0 {
			port = 1433
		}
		return CheckTCP(ctx, "sqlserver", host, port, 4*time.Second)
	}
	return &Result{Kind: kind, Host: host, Port: port, Error: "type de base non vérifiable (fichier local ou inconnu)"}
}
