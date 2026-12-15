package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
)

// UserListerService implements admin.UserLister.
type UserListerService struct {
	authorizer usecasehelper.Authorizer
	users      gateway.UserRepository
}

var _ admin.UserLister = (*UserListerService)(nil)

// NewUserListerService builds the service.
func NewUserListerService(authorizer usecasehelper.Authorizer, users gateway.UserRepository) *UserListerService {
	return &UserListerService{authorizer: authorizer, users: users}
}

// ListUsers implements admin.UserLister.
func (s *UserListerService) ListUsers(ctx context.Context, in input.UserLister) (*output.UserLister, error) {
	if _, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformUserList, model.PlatformObject); err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	// usernames are unique, so the page starts after a username alone
	username, _, err := helper.DecodePageToken(in.PageToken)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	size := in.PageSize
	if size == 0 {
		size = defaultPageSize
	}
	// one more than the page says whether there is a next one
	users, err := s.users.ListUsers(ctx, model.ListUsersParams{
		Query:         in.Query,
		PlatformAdmin: in.PlatformAdmin,
		AfterUsername: username,
		Limit:         size + 1,
	})
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("list users: %w", err))
	}
	out := &output.UserLister{}
	if len(users) > size {
		users = users[:size]
		last := users[size-1]
		out.NextPageToken = helper.EncodePageToken(last.Username, last.ID)
	}
	for _, u := range users {
		out.Users = append(out.Users, toUser(u))
	}
	return out, nil
}
