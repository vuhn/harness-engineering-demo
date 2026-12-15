package jwt

import (
	"context"
	"errors"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
)

// TokenVerifier implements gateway.TokenVerifier for the tokens of TokenIssuer.
type TokenVerifier struct {
	secret []byte
	parser *gojwt.Parser
}

var _ gateway.TokenVerifier = (*TokenVerifier)(nil)

// NewTokenVerifier returns a verifier of HS256 tokens of the issuer. No other
// algorithm is accepted, whatever a token says of itself.
func NewTokenVerifier(secret []byte, issuer string, now func() time.Time) *TokenVerifier {
	return &TokenVerifier{secret: secret, parser: gojwt.NewParser(
		gojwt.WithValidMethods([]string{gojwt.SigningMethodHS256.Alg()}),
		gojwt.WithIssuer(issuer),
		gojwt.WithExpirationRequired(),
		gojwt.WithTimeFunc(now),
	)}
}

// VerifyToken implements gateway.TokenVerifier.
func (v *TokenVerifier) VerifyToken(_ context.Context, token string) (string, error) {
	var claims gojwt.RegisteredClaims
	if _, err := v.parser.ParseWithClaims(token, &claims, func(*gojwt.Token) (any, error) { return v.secret, nil }); err != nil {
		return "", err
	}
	if claims.Subject == "" {
		return "", errors.New("jwt: a token names a user")
	}
	return claims.Subject, nil
}
