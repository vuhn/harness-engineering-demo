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

// UserViewerService implements admin.UserViewer.
type UserViewerService struct {
	authorizer usecasehelper.Authorizer
	users      gateway.UserRepository
}

var _ admin.UserViewer = (*UserViewerService)(nil)

// NewUserViewerService builds the service.
func NewUserViewerService(authorizer usecasehelper.Authorizer, users gateway.UserRepository) *UserViewerService {
	return &UserViewerService{authorizer: authorizer, users: users}
}

// GetUser implements admin.UserViewer. The permission is checked before the user
// is looked up, so a refused caller learns nothing about them.
func (s *UserViewerService) GetUser(ctx context.Context, in input.UserViewer) (*output.UserViewer, error) {
	if _, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformUserView, model.PlatformObject); err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	user, err := s.users.FindUserProfile(ctx, in.UserID)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("get user: find: %w", err))
	}
	if user == nil {
		return nil, apperror.ErrNotFound
	}
	memberships, err := s.users.ListUserMemberships(ctx, user.ID)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("get user: memberships: %w", err))
	}
	out := &output.UserViewer{User: toUser(*user)}
	for _, m := range memberships {
		out.Memberships = append(out.Memberships, output.UserMembership{
			TenantID:     m.TenantID,
			TenantName:   m.TenantName,
			TenantStatus: string(m.TenantStatus),
			Role:         string(m.Role),
		})
	}
	return out, nil
}
