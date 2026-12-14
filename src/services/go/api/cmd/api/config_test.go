package main

import (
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

	const database = "postgres://localhost/x"
	tests := map[string]configCase{
		"complete":    {env: map[string]string{"DATABASE_URL": database, "AUTH_TOKEN_SECRET": testSecret}, wantAddr: "127.0.0.1:50051"},
		"address":     {env: map[string]string{"DATABASE_URL": database, "AUTH_TOKEN_SECRET": testSecret, "API_ADDR": "127.0.0.1:1"}, wantAddr: "127.0.0.1:1"},
		"no database": {env: map[string]string{"AUTH_TOKEN_SECRET": testSecret}, wantErr: "DATABASE_URL"},
		"no secret":   {env: map[string]string{"DATABASE_URL": database}, wantErr: "AUTH_TOKEN_SECRET"},
		"short secret": {env: map[string]string{"DATABASE_URL": database, "AUTH_TOKEN_SECRET": testSecret[:31]},
			wantErr: "AUTH_TOKEN_SECRET"},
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
