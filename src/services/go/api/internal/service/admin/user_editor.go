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

// UserEditorService implements admin.UserEditor.
type UserEditorService struct {
	authorizer usecasehelper.Authorizer
	users      gateway.UserRepository
	activities gateway.ActivityRecorder
}

var _ admin.UserEditor = (*UserEditorService)(nil)

// NewUserEditorService builds the service.
func NewUserEditorService(authorizer usecasehelper.Authorizer, users gateway.UserRepository,
	activities gateway.ActivityRecorder) *UserEditorService {
	return &UserEditorService{authorizer: authorizer, users: users, activities: activities}
}

// EditUser implements admin.UserEditor. The permission is checked before the
// user is touched, so a refused caller learns nothing about them.
func (s *UserEditorService) EditUser(ctx context.Context, in input.UserEditor) (*output.UserEditor, error) {
	actorID, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformUserEdit, model.PlatformObject)
	if err != nil {
		return nil, fmt.Errorf("edit user: %w", err)
	}
	user, err := s.users.RenameUser(ctx, in.UserID, in.DisplayName)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("edit user: %w", err))
	}
	if user == nil {
		return nil, apperror.ErrNotFound
	}
	s.activities.Record(ctx, model.Activity{ActorID: actorID, Action: model.ActionUserEdit, TargetID: user.ID})
	return &output.UserEditor{User: toUser(*user)}, nil
}
