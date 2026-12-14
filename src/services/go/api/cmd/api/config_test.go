package main

import (
	"maps"
	"strings"
	"testing"
)

const testSecret = "test-secret-of-at-least-32-bytes!"

func TestLoadConfig(t *testing.T) {
	type configCase struct {
		env      map[string]string
		wantAddr string
		// wantErr is the setting the error names; empty for none
		wantErr string
	}

	complete := map[string]string{
		"DATABASE_URL": "postgres://localhost/x", "AUTH_TOKEN_SECRET": testSecret,
		"FGA_API_URL": "http://127.0.0.1:8081", "FGA_API_TOKEN": "k", "FGA_STORE_ID": "s", "FGA_MODEL_ID": "m",
	}
	with := func(name, value string) map[string]string {
		env := maps.Clone(complete)
		env[name] = value
		return env
	}
	tests := map[string]configCase{
		"complete":     {env: complete, wantAddr: "127.0.0.1:50051"},
		"address":      {env: with("API_ADDR", "127.0.0.1:1"), wantAddr: "127.0.0.1:1"},
		"no database":  {env: with("DATABASE_URL", ""), wantErr: "DATABASE_URL"},
		"no secret":    {env: with("AUTH_TOKEN_SECRET", ""), wantErr: "AUTH_TOKEN_SECRET"},
		"short secret": {env: with("AUTH_TOKEN_SECRET", testSecret[:31]), wantErr: "AUTH_TOKEN_SECRET"},
		"no fga url":   {env: with("FGA_API_URL", ""), wantErr: "FGA_API_URL"},
		"no fga key":   {env: with("FGA_API_TOKEN", ""), wantErr: "FGA_API_TOKEN"},
		"no store":     {env: with("FGA_STORE_ID", ""), wantErr: "FGA_STORE_ID"},
		"no model":     {env: with("FGA_MODEL_ID", ""), wantErr: "FGA_MODEL_ID"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			cfg, err := loadConfig(func(k string) string { return tc.env[k] })

			named := ""
			if err != nil {
				named, _, _ = strings.Cut(err.Error(), " ")
			}
			var addr string // no config comes with an error
			if cfg != nil {
				addr = cfg.addr
			}
			if named != tc.wantErr || addr != tc.wantAddr {
				t.Errorf("addr %q, err %v; want addr %q, error naming %q", addr, err, tc.wantAddr, tc.wantErr)
			}
		})
	}
}
