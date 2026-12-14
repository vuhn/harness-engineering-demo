package main

import (
	"context"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	type configCase struct {
		env  map[string]string
		want config
	}

	tests := map[string]configCase{
		"defaults stay on loopback": {
			want: config{addr: "127.0.0.1:8080", apiTarget: "127.0.0.1:50051", timeout: 5 * time.Second},
		},
		"overrides": {
			env:  map[string]string{"GATEWAY_ADDR": "0.0.0.0:9000", "API_TARGET": "api:1234"},
			want: config{addr: "0.0.0.0:9000", apiTarget: "api:1234", timeout: 5 * time.Second},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := loadConfig(func(key string) string { return tc.env[key] }); got != tc.want {
				t.Errorf("config = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestBuildSetsReadHeaderTimeout(t *testing.T) {
	srv, closeAPI, err := build(context.Background(), loadConfig(func(string) string { return "" }))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = closeAPI() }()

	if srv.ReadHeaderTimeout != 5*time.Second {
		t.Errorf("ReadHeaderTimeout = %v, want 5s", srv.ReadHeaderTimeout)
	}
	// bounds a slow body on the public route
	if srv.ReadTimeout != 10*time.Second {
		t.Errorf("ReadTimeout = %v, want 10s", srv.ReadTimeout)
	}
}
