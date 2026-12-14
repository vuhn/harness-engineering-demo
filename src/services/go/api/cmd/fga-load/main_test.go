package main

import (
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
)

// runMain makes the test binary run the command instead of its tests, so that a
// test can send real signals to the real main.
const runMain = "RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMain) != "" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// The database accepts and never answers, so the load is under way when the
// signal arrives. It ends by returning, not by being killed.
func TestMainStopsTheLoadOnASignal(t *testing.T) {
	type signalCase struct{ sig syscall.Signal }
	tests := map[string]signalCase{"SIGINT": {sig: syscall.SIGINT}, "SIGTERM": {sig: syscall.SIGTERM}}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// a signal ignored here, as in a background job, would stay ignored in the child
			caught := make(chan os.Signal, 1)
			signal.Notify(caught, tc.sig)
			defer signal.Stop(caught)
			database, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = database.Close() }()
			cmd := exec.Command(os.Args[0])
			cmd.Env = []string{runMain + "=1",
				"DATABASE_URL=postgres://u:p@" + database.Addr().String() + "/x?sslmode=disable",
				"FGA_API_URL=http://127.0.0.1:1", "FGA_API_TOKEN=k",
				"FGA_STORE_ID=01ARZ3NDEKTSV4RRFFQ69G5FAV", "FGA_MODEL_ID=01ARZ3NDEKTSV4RRFFQ69G5FAW"}
			var stderr strings.Builder
			cmd.Stderr = &stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = cmd.Process.Kill() }()
			conn, err := database.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = conn.Close() }()

			if err := cmd.Process.Signal(tc.sig); err != nil {
				t.Fatal(err)
			}
			err = cmd.Wait()

			if code := cmd.ProcessState.ExitCode(); code != 1 || !strings.Contains(stderr.String(), "context canceled") {
				t.Errorf("exit = %v, stderr = %q; want exit 1 for a canceled load", err, stderr.String())
			}
		})
	}
}
