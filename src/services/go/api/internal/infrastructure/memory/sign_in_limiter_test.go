package memory_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/memory"
)

type clock struct{ at time.Time }

func (c *clock) now() time.Time { return c.at }

func key(user string) model.SignInKey {
	return model.SignInKey{Username: user, Address: "10.0.0.7"}
}

// attempt admits one attempt and ends it, and reports whether it was admitted.
func attempt(l *memory.SignInLimiter, user string, outcome model.SignInOutcome) bool {
	if err := l.Reserve(context.Background(), key(user)); err != nil {
		return false
	}
	l.Finish(context.Background(), key(user), outcome)
	return true
}

func fail(t *testing.T, l *memory.SignInLimiter, user string, times int) {
	t.Helper()
	for range times {
		if !attempt(l, user, model.SignInFailed) {
			t.Fatalf("%s: refused too early", user)
		}
	}
}

func TestSignInLimiter(t *testing.T) {
	type limiterCase struct {
		// history runs before the attempt that is checked
		history func(t *testing.T, l *memory.SignInLimiter, c *clock)
		user    string
		wantErr error
	}

	const window = 15 * time.Minute
	tests := map[string]limiterCase{
		"four failures leave one attempt": {
			history: func(t *testing.T, l *memory.SignInLimiter, _ *clock) { fail(t, l, "a", 4) },
			user:    "a",
		},
		"five failures close the key": {
			history: func(t *testing.T, l *memory.SignInLimiter, _ *clock) { fail(t, l, "a", 5) },
			user:    "a", wantErr: apperror.ErrTooManyAttempts,
		},
		"another key is open": {
			history: func(t *testing.T, l *memory.SignInLimiter, _ *clock) { fail(t, l, "a", 5) },
			user:    "b",
		},
		"still closed just before the window ends, whatever was refused meanwhile": {
			history: func(t *testing.T, l *memory.SignInLimiter, c *clock) {
				fail(t, l, "a", 5)
				c.at = c.at.Add(window - time.Second)
				attempt(l, "a", model.SignInFailed)
			},
			user: "a", wantErr: apperror.ErrTooManyAttempts,
		},
		"open when the failures leave the window": {
			history: func(t *testing.T, l *memory.SignInLimiter, c *clock) {
				fail(t, l, "a", 5)
				attempt(l, "a", model.SignInFailed)
				c.at = c.at.Add(window)
			},
			user: "a",
		},
		"a success forgets the failures": {
			history: func(t *testing.T, l *memory.SignInLimiter, _ *clock) {
				fail(t, l, "a", 4)
				attempt(l, "a", model.SignInSucceeded)
				fail(t, l, "a", 4)
			},
			user: "a",
		},
		"an abandoned attempt is not counted": {
			history: func(_ *testing.T, l *memory.SignInLimiter, _ *clock) {
				for range 10 {
					attempt(l, "a", model.SignInAbandoned)
				}
			},
			user: "a",
		},
		"attempts under way count": {
			history: func(_ *testing.T, l *memory.SignInLimiter, _ *clock) {
				for range 5 {
					_ = l.Reserve(context.Background(), key("a"))
				}
			},
			user: "a", wantErr: apperror.ErrTooManyAttempts,
		},
		// the table holds two keys
		"a full table keeps the closed key": {
			history: func(t *testing.T, l *memory.SignInLimiter, _ *clock) {
				fail(t, l, "a", 5)
				fail(t, l, "b", 1)
				fail(t, l, "c", 1) // evicts b
			},
			user: "a", wantErr: apperror.ErrTooManyAttempts,
		},
		"a full table evicts the oldest of the fewest": {
			history: func(t *testing.T, l *memory.SignInLimiter, c *clock) {
				fail(t, l, "a", 5)
				c.at = c.at.Add(time.Second)
				fail(t, l, "b", 5)
				fail(t, l, "c", 1) // evicts a
			},
			user: "a",
		},
		"a full table of attempts under way admits no new key": {
			history: func(_ *testing.T, l *memory.SignInLimiter, _ *clock) {
				_ = l.Reserve(context.Background(), key("a"))
				_ = l.Reserve(context.Background(), key("b"))
			},
			user: "c", wantErr: apperror.ErrTooManyAttempts,
		},
		"expired keys make room": {
			history: func(t *testing.T, l *memory.SignInLimiter, c *clock) {
				fail(t, l, "a", 5)
				fail(t, l, "b", 5)
				c.at = c.at.Add(window)
			},
			user: "c",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			c := &clock{at: time.Unix(1_000_000, 0)}
			l := memory.NewSignInLimiter(5, window, 2, c.now)
			tc.history(t, l, c)

			err := l.Reserve(context.Background(), key(tc.user))

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

// T3.tla BoundedFailures: attempts made at once get no more than the limit.
func TestSignInLimiterConcurrentAttempts(t *testing.T) {
	l := memory.NewSignInLimiter(5, 15*time.Minute, 100, time.Now)
	var admitted atomic.Int32
	var wg sync.WaitGroup
	start, verdict := make(chan struct{}), make(chan struct{})
	var asked sync.WaitGroup
	for range 50 {
		asked.Add(1)
		wg.Go(func() {
			<-start
			err := l.Reserve(context.Background(), key("a"))
			asked.Done()
			if err != nil {
				return
			}
			admitted.Add(1)
			<-verdict // no failure is recorded until everyone has asked
			l.Finish(context.Background(), key("a"), model.SignInFailed)
		})
	}

	close(start)
	asked.Wait()
	close(verdict)
	wg.Wait()

	if got := admitted.Load(); got != 5 {
		t.Errorf("admitted = %d, want 5", got)
	}
}
