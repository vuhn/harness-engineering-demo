# Go production patterns

Read this when a task touches an entry point, startup or shutdown, goroutines or channels, configuration, or logging of HTTP traffic. `docs/harness/layer-structure.md` wins where the two disagree.

Adapted from the `go-best-practices` skill in [poteto/noodle](https://github.com/poteto/noodle/tree/82d2921c52370f23f29086de81ccfb600939c037/.agents/skills/go-best-practices) (MIT), rewritten for backend services. Its CLI-only patterns are left out: config file discovery, cross-platform (XDG) paths and golden rendering tests.

These apply to code you add or change. Do not rewrite untouched code to match (layer-structure.md "Touching existing code").

## 1. `main` is a stub

`main` calls `run() error` and exits on its error. `log.Fatal` belongs only in `main`: it skips every `defer`.

```go
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
```

Diagnostics such as pprof are off unless an environment variable turns them on. `loadConfig` reads it; serve them on their own mux, bound to loopback.

## 2. One bootstrap path

The server and its tests build the graph through the same function (`build`, which calls `newServer` with the stores). A second wiring path drifts. A test swaps gateways, never the wiring.

## 3. Ordered, bounded shutdown

A long-running process stops on `SIGINT` and `SIGTERM`: stop taking calls, finish those in flight, then close what they use (dependents before dependencies). Bound the wait, and force the stop when it passes. Independent cleanups may run in parallel (`wg.Go`) under the same deadline.

```go
func serve(ctx context.Context, srv *grpc.Server, lis net.Listener, grace time.Duration) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	failed := make(chan error, 1) // buffered: the goroutine never leaks
	go func() { failed <- srv.Serve(lis) }()

	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	force := time.AfterFunc(grace, srv.Stop)
	defer force.Stop()
	srv.GracefulStop()
	return nil
}
```

For `net/http`, `srv.Shutdown(ctx)` with a timeout context, then `srv.Close()` if it fails. The caller closes the pool and client connections after this returns.

## 4. Every goroutine has an owner

Whoever starts a goroutine knows how it ends (context, closed channel) and waits for it. No fire-and-forget from a request.

A publisher never blocks on a slow subscriber. Choose the drop policy, write it in the doc comment, and count or report drops.

```go
select {
case ch <- event:
default: // full: drop, the publisher never waits
}
```

Work that must not be lost does not go through a droppable channel: use the queue or the database.

## 5. Test concurrency deterministically

- `testing/synctest` for timers, timeouts and ordering, never `time.Sleep` to wait for another goroutine. It does not cover real network or database I/O.
- A package that starts goroutines has a leak check (`go.uber.org/goleak`, `goleak.VerifyNone(t)`); it does not work with `t.Parallel()`. Adding the module is part of that task.
- A deadlock or race fix starts with a test that fails on it.
- Tie goroutines in a test to it with `t.Context()` and `t.Cleanup`.
- Run `go test -race` on the packages you changed. The project check does not.

## 6. Explicit configuration

`loadConfig(getenv)` is the only reader of the environment (layer-structure.md rule 10): defaults first, the environment over them, and an error naming the first setting that is missing or unusable. Fail at startup, not on first use. If a second source (a file, flags) is added, write the precedence order down.

## 7. Never log secrets

No password, token, key, `authorization` header or connection string in a log record or an error message, at any level.

For debugging outbound HTTP, wrap `http.RoundTripper` in the adapter under `infrastructure/`: log only at debug level, check `logger.Enabled` before building the record, and replace the value of any header whose name contains `authorization`, `cookie`, `api-key`, `token` or `secret`. Drop query strings. The logger is injected, never `slog.Default()`. This traces traffic only: errors are still returned unlogged (rule 14).
