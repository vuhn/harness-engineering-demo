// Package jwt adapts signed JSON web tokens.
package jwt

import (
	"context"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// TokenIssuer implements gateway.TokenIssuer with HS256 tokens.
type TokenIssuer struct {
	secret   []byte
	issuer   string
	lifetime time.Duration
	now      func() time.Time
}

var _ gateway.TokenIssuer = (*TokenIssuer)(nil)

// NewTokenIssuer returns an issuer signing with secret.
func NewTokenIssuer(secret []byte, issuer string, lifetime time.Duration, now func() time.Time) *TokenIssuer {
	return &TokenIssuer{secret: secret, issuer: issuer, lifetime: lifetime, now: now}
}

// IssueToken implements gateway.TokenIssuer.
func (i *TokenIssuer) IssueToken(_ context.Context, userID string) (*model.AccessToken, error) {
	now := i.now()
	signed, err := gojwt.NewWithClaims(gojwt.SigningMethodHS256, gojwt.RegisteredClaims{
		Issuer:    i.issuer,
		Subject:   userID,
		IssuedAt:  gojwt.NewNumericDate(now),
		ExpiresAt: gojwt.NewNumericDate(now.Add(i.lifetime)),
	}).SignedString(i.secret)
	if err != nil {
		return nil, err
	}
	return &model.AccessToken{Value: signed, ExpiresIn: i.lifetime}, nil
}
