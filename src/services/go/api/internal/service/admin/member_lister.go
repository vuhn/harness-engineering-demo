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

// MemberListerService implements admin.MemberLister.
type MemberListerService struct {
	authorizer usecasehelper.Authorizer
	tenants    gateway.TenantRepository
	members    gateway.MembershipRepository
}

var _ admin.MemberLister = (*MemberListerService)(nil)

// NewMemberListerService builds the service.
func NewMemberListerService(authorizer usecasehelper.Authorizer, tenants gateway.TenantRepository,
	members gateway.MembershipRepository) *MemberListerService {
	return &MemberListerService{authorizer: authorizer, tenants: tenants, members: members}
}

// ListTenantMembers implements admin.MemberLister.
func (s *MemberListerService) ListTenantMembers(ctx context.Context, in input.MemberLister) (*output.MemberLister, error) {
	if _, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformTenantView, model.PlatformObject); err != nil {
		return nil, fmt.Errorf("list tenant members: %w", err)
	}
	username, _, err := helper.DecodePageToken(in.PageToken)
	if err != nil {
		return nil, fmt.Errorf("list tenant members: %w", err)
	}
	tenant, err := s.tenants.FindTenant(ctx, in.TenantID)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("list tenant members: find tenant: %w", err))
	}
	if tenant == nil {
		return nil, apperror.ErrNotFound
	}
	size := in.PageSize
	if size == 0 {
		size = defaultPageSize
	}
	// one more than the page says whether there is a next one
	members, err := s.members.ListMembers(ctx, model.ListMembersParams{TenantID: tenant.ID, AfterUsername: username, Limit: size + 1})
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("list tenant members: %w", err))
	}
	out := &output.MemberLister{}
	if len(members) > size {
		members = members[:size]
		last := members[size-1]
		out.NextPageToken = helper.EncodePageToken(last.Username, last.UserID)
	}
	for _, m := range members {
		out.Members = append(out.Members, toMember(m))
	}
	return out, nil
}
