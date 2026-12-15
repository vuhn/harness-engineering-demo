// Package memory keeps state inside this process: it is lost on restart and is
// not shared between instances.
package memory

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

type signInRecord struct {
	failures []time.Time // oldest first
	pending  int         // admitted attempts not yet finished
}

// SignInLimiter implements gateway.SignInLimiter over a sliding window. Every
// method is one step under one mutex.
type SignInLimiter struct {
	limit   int
	window  time.Duration
	maxKeys int
	now     func() time.Time

	mu      sync.Mutex
	records map[model.SignInKey]*signInRecord
}

var _ gateway.SignInLimiter = (*SignInLimiter)(nil)

// NewSignInLimiter admits limit failures per key within window and remembers at
// most maxKeys keys.
func NewSignInLimiter(limit int, window time.Duration, maxKeys int, now func() time.Time) *SignInLimiter {
	return &SignInLimiter{limit: limit, window: window, maxKeys: maxKeys, now: now,
		records: map[model.SignInKey]*signInRecord{}}
}

// Reserve implements gateway.SignInLimiter.
func (l *SignInLimiter) Reserve(_ context.Context, key model.SignInKey) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	r := l.records[key]
	if r == nil {
		if len(l.records) >= l.maxKeys && !l.makeRoom() {
			return apperror.ErrTooManyAttempts
		}
		r = &signInRecord{}
		l.records[key] = r
	}
	l.expire(r)
	if len(r.failures)+r.pending >= l.limit {
		return apperror.ErrTooManyAttempts
	}
	r.pending++
	return nil
}

// Finish implements gateway.SignInLimiter. A success forgets the key's failures.
func (l *SignInLimiter) Finish(_ context.Context, key model.SignInKey, outcome model.SignInOutcome) {
	l.mu.Lock()
	defer l.mu.Unlock()
	r := l.records[key]
	if r == nil || r.pending == 0 {
		return
	}
	r.pending--
	switch outcome {
	case model.SignInFailed:
		r.failures = append(r.failures, l.now())
	case model.SignInSucceeded:
		r.failures = nil
	case model.SignInAbandoned:
	}
	if r.pending == 0 && len(r.failures) == 0 {
		delete(l.records, key)
	}
}

// expire drops the failures that have left the window.
func (l *SignInLimiter) expire(r *signInRecord) {
	cutoff := l.now().Add(-l.window)
	r.failures = slices.DeleteFunc(r.failures, func(at time.Time) bool { return !at.After(cutoff) })
}

// makeRoom drops the keys with nothing to remember. When that frees nothing it
// evicts the key with the fewest failures, the oldest of those, so that filling
// the table does not reopen a key that is closed. A key with an attempt under
// way stays; false means every key has one.
func (l *SignInLimiter) makeRoom() bool {
	var victim model.SignInKey
	var worst *signInRecord
	for key, r := range l.records {
		l.expire(r)
		if r.pending > 0 {
			continue
		}
		if len(r.failures) == 0 {
			delete(l.records, key)
			continue
		}
		if worst == nil || len(r.failures) < len(worst.failures) ||
			len(r.failures) == len(worst.failures) && r.failures[len(r.failures)-1].Before(worst.failures[len(worst.failures)-1]) {
			victim, worst = key, r
		}
	}
	if len(l.records) < l.maxKeys {
		return true
	}
	if worst == nil {
		return false
	}
	delete(l.records, victim)
	return true
}
