package main

import (
	"maps"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
)

func TestLoadConfig(t *testing.T) {
	all := map[string]string{
		"DATABASE_URL": "db", "FGA_API_URL": "url", "FGA_API_TOKEN": "token", "FGA_STORE_ID": "store", "FGA_MODEL_ID": "model",
	}
	type configCase struct {
		missing string
		want    *config
		wantMsg string
	}
	full := &config{databaseURL: "db", fga: openfga.Config{APIURL: "url", APIToken: "token", StoreID: "store", ModelID: "model"}, pageSize: 1000}
	message := func(name string) string { return name + " is not set: run make fga-setup, then make fga-load" }
	tests := map[string]configCase{
		"all set":     {want: full},
		"no database": {missing: "DATABASE_URL", wantMsg: message("DATABASE_URL")},
		"no url":      {missing: "FGA_API_URL", wantMsg: message("FGA_API_URL")},
		"no key":      {missing: "FGA_API_TOKEN", wantMsg: message("FGA_API_TOKEN")},
		"no store":    {missing: "FGA_STORE_ID", wantMsg: message("FGA_STORE_ID")},
		"no model":    {missing: "FGA_MODEL_ID", wantMsg: message("FGA_MODEL_ID")},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			env := maps.Clone(all)
			delete(env, tc.missing)
			got, err := loadConfig(func(key string) string { return env[key] })
			msg := ""
			if err != nil {
				msg = err.Error()
			}
			if diff := cmp.Diff(tc.want, got, cmp.AllowUnexported(config{})); diff != "" || msg != tc.wantMsg {
				t.Errorf("loadConfig (-want +got):\n%s\nmessage = %q, want %q", diff, msg, tc.wantMsg)
			}
		})
	}
}
