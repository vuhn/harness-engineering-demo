// Package argon2 adapts the argon2id password hash.
package argon2

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
)

// The cost of a hash, as the seed data has it. A stored hash may not ask for
// more memory, so that what verifying takes stays bounded.
const (
	memoryKiB  = 64 * 1024
	iterations = 3
	threads    = 2
	saltBytes  = 16
	keyBytes   = 32
	// the most passes a stored hash may ask for
	maxIterations = 10
)

var errMalformedHash = errors.New("argon2: malformed password hash")

type hash struct {
	memory     uint32
	iterations uint32
	threads    uint8
	salt       []byte
	key        []byte
}

// PasswordVerifier implements gateway.PasswordVerifier and gateway.PasswordHasher
// for hashes in the "$argon2id$v=19$m=...,t=...,p=...$salt$key" form. Hashing and
// verifying share the slots, so that together they stay within the memory bound.
type PasswordVerifier struct {
	slots chan struct{}
	// what a password of no user is verified against
	nobody hash
}

var (
	_ gateway.PasswordVerifier = (*PasswordVerifier)(nil)
	_ gateway.PasswordHasher   = (*PasswordVerifier)(nil)
)

// NewPasswordVerifier returns a verifier running at most concurrent
// verifications at once.
func NewPasswordVerifier(concurrent int) (*PasswordVerifier, error) {
	nobody := hash{memory: memoryKiB, iterations: iterations, threads: threads,
		salt: make([]byte, saltBytes), key: make([]byte, keyBytes)}
	for _, b := range [][]byte{nobody.salt, nobody.key} {
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
	}
	return &PasswordVerifier{slots: make(chan struct{}, concurrent), nobody: nobody}, nil
}

// Verify implements gateway.PasswordVerifier. A verification that has started is
// not given up, so that a caller cannot learn nothing and still spend no attempt.
func (v *PasswordVerifier) Verify(ctx context.Context, password, encoded string) (bool, error) {
	want := &v.nobody
	if encoded != "" {
		var err error
		if want, err = parse(encoded); err != nil {
			return false, err
		}
	}
	select {
	case v.slots <- struct{}{}:
	default:
		return false, apperror.ErrTooManyAttempts
	}
	defer func() { <-v.slots }()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	got := argon2.IDKey([]byte(password), want.salt, want.iterations, want.memory, want.threads, uint32(len(want.key)))
	return subtle.ConstantTimeCompare(got, want.key) == 1 && encoded != "", nil
}

// Hash implements gateway.PasswordHasher. Unlike Verify it waits for a slot: the
// caller is known and allowed, and the public sign-in must not turn it away.
func (v *PasswordVerifier) Hash(ctx context.Context, password string) (string, error) {
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	select {
	case v.slots <- struct{}{}:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	defer func() { <-v.slots }()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, iterations, memoryKiB, threads, keyBytes)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memoryKiB, iterations, threads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

func parse(encoded string) (*hash, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return nil, errMalformedHash
	}
	var h hash
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &h.memory, &h.iterations, &h.threads); err != nil {
		return nil, errMalformedHash
	}
	var saltErr, keyErr error
	h.salt, saltErr = base64.RawStdEncoding.DecodeString(parts[4])
	h.key, keyErr = base64.RawStdEncoding.DecodeString(parts[5])
	if saltErr != nil || keyErr != nil || len(h.salt) == 0 || len(h.key) < saltBytes || len(h.key) > 2*keyBytes ||
		h.memory == 0 || h.memory > memoryKiB || h.iterations == 0 || h.iterations > maxIterations || h.threads == 0 {
		return nil, errMalformedHash
	}
	return &h, nil
}
