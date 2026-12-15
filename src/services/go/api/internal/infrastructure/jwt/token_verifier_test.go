package jwt_test

import (
	"context"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/jwt"
)

func TestVerifyToken(t *testing.T) {
	type verifyCase struct {
		token   string
		wantID  string
		wantErr bool
	}
	secret := []byte("0123456789abcdef0123456789abcdef")
	now := time.Unix(1_800_000_000, 0)
	clock := func() time.Time { return now }

	sign := func(method gojwt.SigningMethod, key any, claims gojwt.RegisteredClaims) string {
		s, err := gojwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	claims := func(change func(c *gojwt.RegisteredClaims)) gojwt.RegisteredClaims {
		c := gojwt.RegisteredClaims{Issuer: "kh", Subject: "u1", ExpiresAt: gojwt.NewNumericDate(now.Add(time.Minute))}
		change(&c)
		return c
	}
	good := claims(func(*gojwt.RegisteredClaims) {})
	issued, err := jwt.NewTokenIssuer(secret, "kh", time.Hour, clock).IssueToken(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]verifyCase{
		"a token of the issuer": {token: issued.Value, wantID: "u1"},
		"empty":                 {wantErr: true},
		"not a token":           {token: "abc", wantErr: true},
		"another secret": {wantErr: true,
			token: sign(gojwt.SigningMethodHS256, []byte("another-secret-another-secret-00"), good)},
		"another algorithm": {wantErr: true, token: sign(gojwt.SigningMethodHS512, secret, good)},
		"unsigned":          {wantErr: true, token: sign(gojwt.SigningMethodNone, gojwt.UnsafeAllowNoneSignatureType, good)},
		"expired": {wantErr: true, token: sign(gojwt.SigningMethodHS256, secret,
			claims(func(c *gojwt.RegisteredClaims) { c.ExpiresAt = gojwt.NewNumericDate(now.Add(-time.Second)) }))},
		"never expires": {wantErr: true, token: sign(gojwt.SigningMethodHS256, secret,
			claims(func(c *gojwt.RegisteredClaims) { c.ExpiresAt = nil }))},
		"another issuer": {wantErr: true, token: sign(gojwt.SigningMethodHS256, secret,
			claims(func(c *gojwt.RegisteredClaims) { c.Issuer = "other" }))},
		"no user": {wantErr: true, token: sign(gojwt.SigningMethodHS256, secret,
			claims(func(c *gojwt.RegisteredClaims) { c.Subject = "" }))},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			id, err := jwt.NewTokenVerifier(secret, "kh", clock).VerifyToken(context.Background(), tc.token)

			if id != tc.wantID || (err != nil) != tc.wantErr {
				t.Errorf("VerifyToken = %q, %v", id, err)
			}
		})
	}
}
