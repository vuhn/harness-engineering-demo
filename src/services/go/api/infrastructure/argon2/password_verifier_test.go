package argon2

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
)

// the hash of "demo-password" in seeds/00001_identity.sql
const seedHash = "$argon2id$v=19$m=65536,t=3,p=2$eELOEAfGBgheZAqXNj4ttw$IjfAIkmlgwmbjeiboCrnIKNExT0DvKIQgXLd6vCTIH8"

func newVerifier(t *testing.T, concurrent int) *PasswordVerifier {
	t.Helper()
	v, err := NewPasswordVerifier(concurrent)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestPasswordVerifier(t *testing.T) {
	type verifyCase struct {
		password  string
		hash      string
		wantMatch bool
		wantErr   error
	}

	tests := map[string]verifyCase{
		"a seed user's password": {password: "demo-password", hash: seedHash, wantMatch: true},
		"wrong password":         {password: "Demo-password", hash: seedHash},
		"no user":                {password: "demo-password"},
		"not argon2id":           {password: "x", hash: "$2a$10$abc", wantErr: errMalformedHash},
		"asks too much memory": {password: "x", wantErr: errMalformedHash,
			hash: "$argon2id$v=19$m=4194304,t=3,p=2$eELOEAfGBgheZAqXNj4ttw$IjfAIkmlgwmbjeiboCrnIKNExT0DvKIQgXLd6vCTIH8"},
		"no key": {password: "x", wantErr: errMalformedHash, hash: "$argon2id$v=19$m=65536,t=3,p=2$eELOEAfGBgheZAqXNj4ttw$"},
	}

	v := newVerifier(t, 4)
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			match, err := v.Verify(context.Background(), tc.password, tc.hash)

			if match != tc.wantMatch || !errors.Is(err, tc.wantErr) {
				t.Errorf("got %v, %v; want %v, %v", match, err, tc.wantMatch, tc.wantErr)
			}
		})
	}
}

// T3.tla BoundedSlots: with every slot taken nothing is checked.
func TestPasswordVerifierRefusesWhenBusy(t *testing.T) {
	v := newVerifier(t, 2)
	v.slots <- struct{}{}
	v.slots <- struct{}{}

	for _, hash := range []string{seedHash, ""} {
		if _, err := v.Verify(context.Background(), "demo-password", hash); !errors.Is(err, apperror.ErrTooManyAttempts) {
			t.Errorf("err = %v, want too many attempts", err)
		}
	}
}

// Cancelled before the password is checked: no verdict, and the slot is freed.
func TestPasswordVerifierCancelled(t *testing.T) {
	v := newVerifier(t, 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	match, err := v.Verify(ctx, "demo-password", seedHash)

	if match || !errors.Is(err, context.Canceled) || len(v.slots) != 0 {
		t.Errorf("got %v, %v, %d slots taken", match, err, len(v.slots))
	}
}

// An unknown user costs what the seed users cost.
func TestPasswordVerifierDummyHashCost(t *testing.T) {
	seed, err := parse(seedHash)
	if err != nil {
		t.Fatal(err)
	}
	nobody := newVerifier(t, 1).nobody

	if nobody.memory != seed.memory || nobody.iterations != seed.iterations || nobody.threads != seed.threads ||
		len(nobody.key) != len(seed.key) {
		t.Errorf("dummy cost differs from the seed hashes")
	}
}

func TestPasswordHash(t *testing.T) {
	v := newVerifier(t, 1)

	first, err := v.Hash(context.Background(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	second, err := v.Hash(context.Background(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}

	// the parameters of the seed users, a salt of its own each time
	if !strings.HasPrefix(first, "$argon2id$v=19$m=65536,t=3,p=2$") || first == second ||
		strings.Contains(first, "horse") || len(v.slots) != 0 {
		t.Errorf("hashes %q and %q, %d slots taken", first, second, len(v.slots))
	}
	for password, want := range map[string]bool{"correct horse battery": true, "correct horse batter": false} {
		if match, err := v.Verify(context.Background(), password, first); err != nil || match != want {
			t.Errorf("Verify(%q) = %v, %v, want %v", password, match, err, want)
		}
	}
}

// With every slot taken a hash waits, and gives up only when its context ends.
func TestPasswordHashWaitsForASlot(t *testing.T) {
	v := newVerifier(t, 1)
	v.slots <- struct{}{}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	if hash, err := v.Hash(ctx, "correct horse battery"); hash != "" || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Hash = %q, %v, want a deadline", hash, err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := v.Hash(context.Background(), "correct horse battery")
		done <- err
	}()
	<-v.slots
	if err := <-done; err != nil || len(v.slots) != 0 {
		t.Errorf("err = %v, %d slots taken", err, len(v.slots))
	}
}
