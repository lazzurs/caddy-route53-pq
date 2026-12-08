//go:build e2e

// Package e2e checks TLS key exchange negotiation against a running
// container built from this repository. CI starts the container with
// testdata/e2e.Caddyfile and runs:
//
//	CADDY_E2E_ADDR=127.0.0.1:8443 CADDY_E2E_ROOT_CA=root.crt go test -tags e2e ./e2e/
//
// The server allows only TLS 1.3 with secp384r1mlkem1024, x25519mlkem768
// and secp384r1.
package e2e

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func clientConfig(t *testing.T) *tls.Config {
	t.Helper()
	cfg := &tls.Config{ServerName: "localhost", MinVersion: tls.VersionTLS12}
	if path := os.Getenv("CADDY_E2E_ROOT_CA"); path != "" {
		pem, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read root CA: %v", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			t.Fatalf("no certificates in %s", path)
		}
		cfg.RootCAs = pool
	} else {
		t.Log("CADDY_E2E_ROOT_CA not set: skipping certificate verification")
		cfg.InsecureSkipVerify = true
	}
	return cfg
}

func addr(t *testing.T) string {
	t.Helper()
	a := os.Getenv("CADDY_E2E_ADDR")
	if a == "" {
		t.Skip("CADDY_E2E_ADDR not set")
	}
	return a
}

func dial(t *testing.T, cfg *tls.Config) (*tls.Conn, error) {
	t.Helper()
	d := &net.Dialer{Timeout: 10 * time.Second}
	return tls.DialWithDialer(d, "tcp", addr(t), cfg)
}

func TestHandshakeNegotiates(t *testing.T) {
	for _, tc := range []struct {
		name  string
		curve tls.CurveID
	}{
		{"SecP384r1MLKEM1024", tls.SecP384r1MLKEM1024},
		{"X25519MLKEM768", tls.X25519MLKEM768},
		{"P384 classical fallback", tls.CurveP384},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := clientConfig(t)
			cfg.CurvePreferences = []tls.CurveID{tc.curve}
			conn, err := dial(t, cfg)
			if err != nil {
				t.Fatalf("handshake offering only %v failed: %v", tc.curve, err)
			}
			defer conn.Close()

			st := conn.ConnectionState()
			if st.Version != tls.VersionTLS13 {
				t.Errorf("version = %#x, want TLS 1.3", st.Version)
			}
			if st.CurveID != tc.curve {
				t.Errorf("negotiated %v, want %v", st.CurveID, tc.curve)
			}

			// The connection must serve the site, not just complete a handshake.
			req, _ := http.NewRequest(http.MethodGet, "https://localhost/", nil)
			if err := req.Write(conn); err != nil {
				t.Fatalf("write request: %v", err)
			}
			resp, err := http.ReadResponse(bufio.NewReader(conn), req)
			if err != nil {
				t.Fatalf("read response: %v", err)
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK || strings.TrimSpace(string(body)) != "pq ok" {
				t.Errorf("response = %d %q, want 200 \"pq ok\"", resp.StatusCode, body)
			}
			t.Logf("negotiated %v over TLS 1.3", st.CurveID)
		})
	}
}

func TestHandshakeRejected(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*tls.Config)
	}{
		{"X25519 only", func(c *tls.Config) { c.CurvePreferences = []tls.CurveID{tls.X25519} }},
		{"SecP256r1MLKEM768 only (not in server list)", func(c *tls.Config) {
			c.CurvePreferences = []tls.CurveID{tls.SecP256r1MLKEM768}
		}},
		{"TLS 1.2", func(c *tls.Config) { c.MaxVersion = tls.VersionTLS12 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := clientConfig(t)
			tc.mutate(cfg)
			conn, err := dial(t, cfg)
			if err == nil {
				st := conn.ConnectionState()
				conn.Close()
				t.Fatalf("handshake succeeded (version %#x, group %v), want failure", st.Version, st.CurveID)
			}
			t.Logf("rejected as expected: %v", err)
		})
	}
}
