package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// UserCreatorService implements admin.UserCreator.
type UserCreatorService struct {
	authorizer usecasehelper.Authorizer
	passwords  gateway.PasswordHasher
	users      gateway.UserRepository
	activities gateway.ActivityRecorder
}

var _ admin.UserCreator = (*UserCreatorService)(nil)

// NewUserCreatorService builds the service.
func NewUserCreatorService(authorizer usecasehelper.Authorizer, passwords gateway.PasswordHasher,
	users gateway.UserRepository, activities gateway.ActivityRecorder) *UserCreatorService {
	return &UserCreatorService{authorizer: authorizer, passwords: passwords, users: users, activities: activities}
}

// CreateUser implements admin.UserCreator. Nothing is hashed for a caller who is
// not allowed, and the store alone decides whether the username is free.
func (s *UserCreatorService) CreateUser(ctx context.Context, in input.UserCreator) (*output.UserCreator, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformUserCreate, model.PlatformObject)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	hash, err := s.passwords.Hash(ctx, in.Password)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("create user: hash password: %w", err))
	}
	user, err := s.users.CreateUser(ctx, model.CreateUserParams{
		Username: in.Username, DisplayName: in.DisplayName, PasswordHash: hash,
	})
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("create user: %w", err))
	}
	if user == nil {
		return nil, apperror.ErrAlreadyExists.WithMessage("username is already taken")
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionUserCreate, TargetID: user.ID})
	return &output.UserCreator{User: toUser(*user)}, nil
}
