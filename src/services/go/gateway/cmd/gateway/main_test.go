package main

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"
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

// startCommand starts main in a process of its own, in front of an api at
// apiAddr, and returns it with the address it listens on.
func startCommand(t *testing.T, apiAddr string) (*exec.Cmd, string) {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = []string{runMain + "=1", "GATEWAY_ADDR=127.0.0.1:0", "API_TARGET=" + apiAddr}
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
		if _, rest, found := strings.Cut(line, "listening on "); found {
			addr, _, _ := strings.Cut(rest, ",")
			drained := make(chan struct{})
			go func() { defer close(drained); _, _ = io.Copy(io.Discard, lines) }()
			t.Cleanup(func() { _ = cmd.Process.Kill(); <-drained })
			return cmd, addr
		}
	}
}

// silentServer accepts connections and never answers them, as an api that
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
			api, _ := silentServer(t)
			cmd, _ := startCommand(t, api)

			if err := cmd.Process.Signal(tc.sig); err != nil {
				t.Fatal(err)
			}

			if err := cmd.Wait(); err != nil {
				t.Errorf("exit = %v, want a clean one", err)
			}
		})
	}
}

// A second signal ends a process that is still waiting for a request. It is sent
// until the process ends, as nothing tells when the first one has been taken.
func TestMainASecondSignalEndsADrain(t *testing.T) {
	for name, tc := range signalCases {
		t.Run(name, func(t *testing.T) {
			catch(t, tc.sig)
			api, called := silentServer(t)
			cmd, addr := startCommand(t, api)
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+addr+"/v1/auth/login", strings.NewReader("{}"))
			if err != nil {
				t.Fatal(err)
			}
			answered := make(chan struct{})
			go func() {
				defer close(answered)
				if resp, err := http.DefaultClient.Do(req); err == nil {
					_ = resp.Body.Close()
				}
			}()
			t.Cleanup(func() { cancel(); <-answered })
			<-called // the request is in the handler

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
