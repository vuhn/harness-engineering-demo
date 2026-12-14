package main

import (
	"os"
	"path/filepath"
	"testing"
)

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
