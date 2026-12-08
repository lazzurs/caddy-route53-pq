package main

import (
	"crypto/tls"
	"encoding/json"
	"slices"
	"testing"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddytls"
)

func TestSupportedCurvesMapping(t *testing.T) {
	want := map[string]tls.CurveID{
		"secp256r1mlkem768":  tls.SecP256r1MLKEM768,
		"secp384r1mlkem1024": tls.SecP384r1MLKEM1024,
		"x25519mlkem768":     tls.X25519MLKEM768,
		"x25519":             tls.X25519,
		"secp256r1":          tls.CurveP256,
		"secp384r1":          tls.CurveP384,
		"secp521r1":          tls.CurveP521,
	}
	for name, id := range want {
		got, ok := caddytls.SupportedCurves[name]
		if !ok {
			t.Errorf("curve %q is not registered", name)
			continue
		}
		if got != id {
			t.Errorf("curve %q maps to %v, want %v", name, got, id)
		}
	}
}

func TestRegisterExtraCurvesDoesNotOverwrite(t *testing.T) {
	// Simulate a Caddy release that already maps one of the names.
	supported := map[string]tls.CurveID{"secp384r1mlkem1024": tls.CurveP521}
	registerExtraCurves(supported)
	if got := supported["secp384r1mlkem1024"]; got != tls.CurveP521 {
		t.Errorf("existing entry overwritten: got %v", got)
	}
	if got := supported["secp256r1mlkem768"]; got != tls.SecP256r1MLKEM768 {
		t.Errorf("missing entry not added: got %v", got)
	}
}

const pqCaddyfile = `example.com {
	tls internal {
		protocols tls1.3
		curves secp384r1mlkem1024 secp256r1mlkem768 x25519mlkem768 secp384r1
	}
	respond "ok"
}
`

var pqCurveNames = []string{"secp384r1mlkem1024", "secp256r1mlkem768", "x25519mlkem768", "secp384r1"}

func adaptPQCaddyfile(t *testing.T) []byte {
	t.Helper()
	adapter := caddyfile.Adapter{ServerType: httpcaddyfile.ServerType{}}
	out, warnings, err := adapter.Adapt([]byte(pqCaddyfile), map[string]any{"filename": "Caddyfile"})
	if err != nil {
		t.Fatalf("adapt failed: %v", err)
	}
	for _, w := range warnings {
		t.Logf("warning: %s", w.Message)
	}
	return out
}

func TestCaddyfileWithPQCurvesAdapts(t *testing.T) {
	out := adaptPQCaddyfile(t)

	var cfg struct {
		Apps struct {
			HTTP struct {
				Servers map[string]struct {
					TLSConnectionPolicies []struct {
						Curves []string `json:"curves"`
					} `json:"tls_connection_policies"`
				} `json:"servers"`
			} `json:"http"`
		} `json:"apps"`
	}
	if err := json.Unmarshal(out, &cfg); err != nil {
		t.Fatalf("decode adapted config: %v", err)
	}
	for _, srv := range cfg.Apps.HTTP.Servers {
		for _, p := range srv.TLSConnectionPolicies {
			if slices.Equal(p.Curves, pqCurveNames) {
				return
			}
		}
	}
	t.Fatalf("no TLS connection policy with curves %v in adapted config:\n%s", pqCurveNames, out)
}

func TestPQCaddyfileProvisions(t *testing.T) {
	// Provisioning the TLS connection policies is where Caddy turns curve
	// names into tls.CurveID values; an unknown name fails here even if the
	// Caddyfile adapter accepted it. Validate provisions without starting
	// listeners. Keep Caddy's storage out of the real home directory.
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	var cfg caddy.Config
	if err := json.Unmarshal(adaptPQCaddyfile(t), &cfg); err != nil {
		t.Fatalf("decode adapted config: %v", err)
	}
	if err := caddy.Validate(&cfg); err != nil {
		t.Fatalf("validate: %v", err)
	}
}
