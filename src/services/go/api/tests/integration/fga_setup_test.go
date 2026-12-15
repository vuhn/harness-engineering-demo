package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga/openfgatest"
)

type setupRun struct {
	server      openfga.Config
	databaseURL string
	store       string // a store of this test only, never the developer's
	envFile     string
}

func newSetupRun(t *testing.T) setupRun {
	t.Helper()
	return setupRun{
		server:      openfgatest.Server(t),
		databaseURL: "postgres://localhost/knowledge_hub",
		store:       fmt.Sprintf("kh-test-%d", time.Now().UnixNano()),
		envFile:     filepath.Join(t.TempDir(), ".env.local"),
	}
}

// run runs the fga-setup command and returns what it printed.
func (r setupRun) run(t *testing.T) (string, error) {
	t.Helper()
	env := []string{"DATABASE_URL=" + r.databaseURL, "FGA_API_URL=" + r.server.APIURL, "FGA_API_TOKEN=" + r.server.APIToken}
	out, err := command(t, "fga-setup", env,
		"-store", r.store, "-model", moduleDir+"/openfga/model.fga", "-env-file", r.envFile).CombinedOutput()
	return string(out), err
}

// settings runs the command, which must succeed, and returns the env file it wrote.
func (r setupRun) settings(t *testing.T) map[string]string {
	t.Helper()
	if out, err := r.run(t); err != nil {
		t.Fatalf("fga-setup = %v\n%s", err, out)
	}
	content, err := os.ReadFile(r.envFile)
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]string{}
	for line := range strings.Lines(string(content)) {
		if name, value, found := strings.Cut(strings.TrimSpace(line), "="); found {
			values[name] = strings.Trim(value, "'")
		}
	}
	return values
}

func TestIntegrationSetupTwice(t *testing.T) {
	r := newSetupRun(t)
	first := r.settings(t)
	openfgatest.DeleteStoreAfter(t, openfga.Config{APIURL: r.server.APIURL, APIToken: r.server.APIToken, StoreID: first["FGA_STORE_ID"]})

	second := r.settings(t)

	for name, want := range map[string]string{
		"DATABASE_URL": r.databaseURL, "FGA_API_URL": r.server.APIURL, "FGA_API_TOKEN": r.server.APIToken,
		"FGA_STORE_ID": first["FGA_STORE_ID"], "AUTH_TOKEN_SECRET": first["AUTH_TOKEN_SECRET"],
	} {
		if want == "" || second[name] != want {
			t.Errorf("%s of the second run = %q, want %q", name, second[name], want)
		}
	}
	if second["FGA_MODEL_ID"] == "" {
		t.Error("env file has no FGA_MODEL_ID")
	}
	info, err := os.Stat(r.envFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("env file mode = %v, want 0600", info.Mode().Perm())
	}
}

func TestIntegrationSetupWithWrongKeyWritesNothing(t *testing.T) {
	r := newSetupRun(t)
	r.server.APIToken = "not-the-key"
	if out, err := r.run(t); err == nil {
		t.Fatalf("setup succeeded with a wrong key: %s", out)
	}
	if _, err := os.Stat(r.envFile); !os.IsNotExist(err) {
		t.Errorf("env file exists: %v", err)
	}
}
