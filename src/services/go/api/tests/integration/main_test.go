// Package integration runs the built commands of api against a Postgres in a
// Testcontainers container, loaded per test with the YAML fixtures of
// testdata/fixtures (never the seeds), and the local OpenFGA in throwaway
// stores (make integration-test). Every test is skipped when it is not configured.
//
// A test of a call reads its request and the response it expects from
// testdata/cases and compares the response with go-cmp.
package integration

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
)

const (
	testSecret = "test-secret-of-at-least-32-bytes!"
	// the folder of the api module, from this one
	moduleDir = "../.."
)

// binDir holds the commands built for this run.
var binDir string

var buildCommands = sync.OnceValue(func() error {
	cmd := exec.Command("go", "build", "-o", binDir+string(os.PathSeparator), "./cmd/api", "./cmd/fga-setup", "./cmd/fga-load")
	cmd.Dir = moduleDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build the commands: %w\n%s", err, out)
	}
	return nil
})

func TestMain(m *testing.M) { os.Exit(run(m)) }

// run starts the containers of this run when TEST_INTEGRATION is set (make
// integration-test), and always removes them and the built commands at its end.
// Without it every test is skipped and Docker is not used.
func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "api-integration-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	binDir = dir
	defer os.RemoveAll(dir)
	if os.Getenv("TEST_INTEGRATION") != "" {
		ctx := context.Background()
		pg, err := startPostgres(ctx, moduleDir+"/migrations")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer pg.Terminate()
		sharedPostgres = pg
		fga, err := startOpenFGA(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer fga.Terminate()
		// the helpers of openfgatest read the server from here
		os.Setenv("TEST_FGA_API_URL", fga.url)
		os.Setenv("TEST_FGA_API_TOKEN", fgaKey)
	}
	return m.Run()
}

// command is the built command name with only env as its environment. The
// commands are built on first use, so a skipped run builds nothing.
func command(t *testing.T, name string, env []string, args ...string) *exec.Cmd {
	t.Helper()
	if err := buildCommands(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(filepath.Join(binDir, name), args...)
	cmd.Env = env
	return cmd
}

func fgaEnv(databaseURL string, fga openfga.Config) []string {
	return []string{"DATABASE_URL=" + databaseURL, "FGA_API_URL=" + fga.APIURL, "FGA_API_TOKEN=" + fga.APIToken,
		"FGA_STORE_ID=" + fga.StoreID, "FGA_MODEL_ID=" + fga.ModelID}
}

// startAPI starts the api command over the database and the store, stops it
// after the test and returns a connection to it.
func startAPI(t *testing.T, databaseURL string, fga openfga.Config) *grpc.ClientConn {
	t.Helper()
	cmd := command(t, "api", append(fgaEnv(databaseURL, fga), "API_ADDR=127.0.0.1:0", "AUTH_TOKEN_SECRET="+testSecret))
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewReader(stderr)
	drained := make(chan struct{})
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-drained
		_ = cmd.Wait()
	})
	var addr string
	var output strings.Builder
	for addr == "" {
		line, err := lines.ReadString('\n')
		output.WriteString(line)
		if err != nil {
			close(drained)
			t.Fatalf("api did not start: %v\n%s", err, output.String())
		}
		_, addr, _ = strings.Cut(strings.TrimSpace(line), "listening on ")
	}
	go func() { defer close(drained); _, _ = io.Copy(io.Discard, lines) }()

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// as is a context that carries the token, or nothing when it is empty.
func as(t *testing.T, token string) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	if token == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}
