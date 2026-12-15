package jwt_test

import (
	"context"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/jwt"
)

func TestIssueToken(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	now := time.Unix(1_800_000_000, 0)
	issuer := jwt.NewTokenIssuer(secret, "kh", time.Hour, func() time.Time { return now })

	token, err := issuer.IssueToken(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}

	var claims gojwt.RegisteredClaims
	_, err = gojwt.ParseWithClaims(token.Value, &claims, func(*gojwt.Token) (any, error) { return secret, nil },
		gojwt.WithValidMethods([]string{"HS256"}), gojwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "user-1" || claims.Issuer != "kh" || !claims.IssuedAt.Time.Equal(now) ||
		!claims.ExpiresAt.Time.Equal(now.Add(time.Hour)) || token.ExpiresIn != time.Hour {
		t.Errorf("claims = %+v, lifetime %v", claims, token.ExpiresIn)
	}
}
