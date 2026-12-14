package main

import (
	"bufio"
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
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

// startCommand starts main in a process of its own, over a database at
// databaseAddr, and returns it with the address it listens on.
func startCommand(t *testing.T, databaseAddr string) (*exec.Cmd, string) {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = []string{runMain + "=1", "API_ADDR=127.0.0.1:0",
		"DATABASE_URL=postgres://u:p@" + databaseAddr + "/x?sslmode=disable", "AUTH_TOKEN_SECRET=" + testSecret,
		"FGA_API_URL=http://127.0.0.1:1", "FGA_API_TOKEN=k",
		"FGA_STORE_ID=01ARZ3NDEKTSV4RRFFQ69G5FAV", "FGA_MODEL_ID=01ARZ3NDEKTSV4RRFFQ69G5FAW"}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })

	lines := bufio.NewReader(stderr)
	for {
		line, err := lines.ReadString('\n')
		if err != nil {
			t.Fatalf("the command did not start: %v", err)
		}
		if _, addr, found := strings.Cut(strings.TrimSpace(line), "listening on "); found {
			drained := make(chan struct{})
			go func() { defer close(drained); _, _ = io.Copy(io.Discard, lines) }()
			t.Cleanup(func() { _ = cmd.Process.Kill(); <-drained })
			return cmd, addr
		}
	}
}

// silentServer accepts connections and never answers them, as a database that
// hangs. Each accepted connection is announced on the channel.
func silentServer(t *testing.T) (string, <-chan struct{}) {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	accepted, done := make(chan struct{}, 16), make(chan struct{})
	go func() {
		defer close(done)
		var conns []net.Conn
		for {
			conn, err := lis.Accept()
			if err != nil {
				break
			}
			conns = append(conns, conn)
			accepted <- struct{}{}
		}
		for _, conn := range conns {
			_ = conn.Close()
		}
	}()
	t.Cleanup(func() { _ = lis.Close(); <-done })
	return lis.Addr().String(), accepted
}

// catch makes sure a child starts with the default handling of sig: one that is
// ignored here, as in a background job, would stay ignored there.
func catch(t *testing.T, sig os.Signal) {
	t.Helper()
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, sig)
	t.Cleanup(func() { signal.Stop(ch) })
}

type signalCase struct{ sig syscall.Signal }

var signalCases = map[string]signalCase{"SIGINT": {sig: syscall.SIGINT}, "SIGTERM": {sig: syscall.SIGTERM}}

func TestMainExitsCleanlyOnASignal(t *testing.T) {
	for name, tc := range signalCases {
		t.Run(name, func(t *testing.T) {
			catch(t, tc.sig)
			database, _ := silentServer(t)
			cmd, _ := startCommand(t, database)

			if err := cmd.Process.Signal(tc.sig); err != nil {
				t.Fatal(err)
			}

			if err := cmd.Wait(); err != nil {
				t.Errorf("exit = %v, want a clean one", err)
			}
		})
	}
}

// A second signal ends a process that is still waiting for a call. It is sent
// until the process ends, as nothing tells when the first one has been taken.
func TestMainASecondSignalEndsADrain(t *testing.T) {
	for name, tc := range signalCases {
		t.Run(name, func(t *testing.T) {
			catch(t, tc.sig)
			database, queried := silentServer(t)
			cmd, addr := startCommand(t, database)
			conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			answered := make(chan struct{})
			go func() {
				defer close(answered)
				_, _ = apiv1.NewAuthServiceClient(conn).SignIn(ctx, &apiv1.SignInRequest{Username: "a", Password: "b"})
			}()
			t.Cleanup(func() { cancel(); <-answered; _ = conn.Close() })
			<-queried // the call is in the handler

			exited := make(chan error, 1)
			go func() { exited <- cmd.Wait() }()
			again := time.NewTicker(50 * time.Millisecond)
			defer again.Stop()
			for running := true; running; {
				_ = cmd.Process.Signal(tc.sig)
				select {
				case err = <-exited:
					running = false
				case <-again.C:
				}
			}

			status, _ := cmd.ProcessState.Sys().(syscall.WaitStatus)
			if !status.Signaled() || status.Signal() != tc.sig {
				t.Errorf("exit = %v, want ended by %v", err, tc.sig)
			}
		})
	}
}
