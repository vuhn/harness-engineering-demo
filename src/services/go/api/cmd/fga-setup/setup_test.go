package main

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestLoadConfig(t *testing.T) {
	type configCase struct {
		missing []string
		want    *config
		wantMsg string
	}
	all := map[string]string{"DATABASE_URL": "db", "FGA_API_URL": "url", "FGA_API_TOKEN": "token"}
	message := func(name string) string { return name + " is not set: run make fga-setup" }
	tests := map[string]configCase{
		"all set":     {want: &config{databaseURL: "db", fgaURL: "url", fgaToken: "token", storeName: "knowledge-hub"}},
		"no database": {missing: []string{"DATABASE_URL"}, wantMsg: message("DATABASE_URL")},
		"no url":      {missing: []string{"FGA_API_URL"}, wantMsg: message("FGA_API_URL")},
		"no key":      {missing: []string{"FGA_API_TOKEN"}, wantMsg: message("FGA_API_TOKEN")},
		"none set, the first is named": {missing: []string{"DATABASE_URL", "FGA_API_URL", "FGA_API_TOKEN"},
			wantMsg: message("DATABASE_URL")},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			env := maps.Clone(all)
			for _, key := range tc.missing {
				delete(env, key)
			}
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

func TestTokenSecretIsKept(t *testing.T) {
	const kept = "0123456789012345678901234567890123456789"
	type secretCase struct {
		file     string
		wantKept bool
	}
	tests := map[string]secretCase{
		"no file":            {},
		"a long enough one":  {file: "A='b'\nAUTH_TOKEN_SECRET='" + kept + "'\n", wantKept: true},
		"a too short one":    {file: "AUTH_TOKEN_SECRET='short'\n"},
		"no secret in there": {file: "A='b'\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".env.local")
			if err := os.WriteFile(path, []byte(tc.file), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := tokenSecret(path)
			if err != nil {
				t.Fatal(err)
			}
			if (got == kept) != tc.wantKept || len(got) < minSecretBytes {
				t.Errorf("secret = %q, want kept %v and at least %d bytes", got, tc.wantKept, minSecretBytes)
			}
		})
	}
}

func TestWriteEnvFile(t *testing.T) {
	type writeCase struct {
		value    string
		wantFile string
		wantErr  bool
	}
	const header = "# Written by make fga-setup. Local development values: do not commit.\n"
	tests := map[string]writeCase{
		"a value with shell characters": {value: "a?b=c&d $e", wantFile: header + "K='a?b=c&d $e'\n"},
		"a quote":                       {value: "a'b", wantErr: true},
		"a line break":                  {value: "a\nb", wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".env.local")
			err := writeEnvFile(path, [][2]string{{"K", tc.value}})
			content, _ := os.ReadFile(path)
			if (err != nil) != tc.wantErr || string(content) != tc.wantFile {
				t.Errorf("error = %v, file = %q", err, content)
			}
		})
	}
}
