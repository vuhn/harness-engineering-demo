package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/vuhn/harness-engineering-demo/api/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/usecase"
	"github.com/vuhn/harness-engineering-demo/api/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/output"
)

// The sign-in rules (specs/platform-admin/system-design.md "Login and tokens").
// The composition root builds the adapters with them.
const (
	// SignInFailureLimit failures within SignInFailureWindow close a key.
	SignInFailureLimit  = 5
	SignInFailureWindow = 15 * time.Minute
	// SignInTrackedKeys bounds how many keys failures are remembered for.
	SignInTrackedKeys = 10_000
	// ConcurrentVerifications bounds the memory that checking passwords takes.
	ConcurrentVerifications = 4
	// TokenLifetime is how long a sign-in lasts.
	TokenLifetime = time.Hour
)

// PasswordSignInService implements usecase.PasswordSignIn.
type PasswordSignInService struct {
	limiter   gateway.SignInLimiter
	users     gateway.UserRepository
	passwords gateway.PasswordVerifier
	tokens    gateway.TokenIssuer
	log       *slog.Logger
}

var _ usecase.PasswordSignIn = (*PasswordSignInService)(nil)

// NewPasswordSignInService builds the service.
func NewPasswordSignInService(limiter gateway.SignInLimiter, users gateway.UserRepository,
	passwords gateway.PasswordVerifier, tokens gateway.TokenIssuer, log *slog.Logger) *PasswordSignInService {
	return &PasswordSignInService{limiter: limiter, users: users, passwords: passwords, tokens: tokens, log: log}
}

// SignIn implements usecase.PasswordSignIn. An unknown user, a wrong password
// and a deactivated user get the same answer for the same work.
func (s *PasswordSignInService) SignIn(ctx context.Context, in input.PasswordSignIn) (*output.PasswordSignIn, error) {
	key := model.SignInKey{Username: strings.ToLower(in.Username), Address: in.ClientAddress}
	if err := s.limiter.Reserve(ctx, key); err != nil {
		return nil, fmt.Errorf("sign in: %w", err)
	}
	outcome := model.SignInAbandoned
	defer func() { s.limiter.Finish(ctx, key, outcome) }()

	user, err := s.users.FindUser(ctx, in.Username)
	if err != nil {
		s.log.ErrorContext(ctx, "sign in: find user", "error", err)
		return nil, apperror.ErrUnavailable.WithCause(err)
	}
	var hash string // none for no user: verified against nobody
	if user != nil {
		hash = user.PasswordHash
	}
	matches, err := s.passwords.Verify(ctx, in.Password, hash)
	if err != nil {
		// being busy is a refusal, not a failure
		if errors.Is(err, apperror.ErrTooManyAttempts) {
			return nil, fmt.Errorf("sign in: %w", err)
		}
		s.log.ErrorContext(ctx, "sign in: verify password", "error", err)
		return nil, apperror.ErrInternal.WithCause(err)
	}
	if user == nil || !matches || user.Status != model.UserActive {
		outcome = model.SignInFailed
		return nil, apperror.ErrInvalidCredentials
	}
	token, err := s.tokens.IssueToken(ctx, user.ID)
	if err != nil {
		s.log.ErrorContext(ctx, "sign in: issue token", "error", err)
		return nil, apperror.ErrInternal.WithCause(err)
	}
	outcome = model.SignInSucceeded
	return &output.PasswordSignIn{AccessToken: token.Value, ExpiresIn: token.ExpiresIn}, nil
}
