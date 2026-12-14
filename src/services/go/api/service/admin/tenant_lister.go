// Package admin implements the operations of the platform admin.
package admin

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/output"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/usecase/helper"
)

const defaultPageSize = 50

// platform is what every platform permission is checked on.
var platform = model.Object{Type: model.ObjectPlatform, ID: model.PlatformID}

// TenantListerService implements admin.TenantLister.
type TenantListerService struct {
	authorizer usecasehelper.Authorizer
	tenants    gateway.TenantRepository
}

var _ admin.TenantLister = (*TenantListerService)(nil)

// NewTenantListerService builds the service.
func NewTenantListerService(authorizer usecasehelper.Authorizer, tenants gateway.TenantRepository) *TenantListerService {
	return &TenantListerService{authorizer: authorizer, tenants: tenants}
}

// ListTenants implements admin.TenantLister.
func (s *TenantListerService) ListTenants(ctx context.Context, in input.TenantLister) (*output.TenantLister, error) {
	if _, err := s.authorizer.Authorize(ctx, in.Token, model.PermissionPlatformTenantList, platform); err != nil {
		return nil, fmt.Errorf("list tenants: %w", err)
	}
	name, id, err := helper.DecodePageToken(in.PageToken)
	if err != nil {
		return nil, fmt.Errorf("list tenants: %w", err)
	}
	size := in.PageSize
	if size == 0 {
		size = defaultPageSize
	}
	// one more than the page says whether there is a next one
	tenants, err := s.tenants.ListTenants(ctx, model.ListTenantsParams{
		Status: model.TenantStatus(in.Status),
		After:  model.TenantCursor{Name: name, ID: id},
		Limit:  size + 1,
	})
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("list tenants: %w", err))
	}
	out := &output.TenantLister{}
	if len(tenants) > size {
		tenants = tenants[:size]
		last := tenants[size-1]
		out.NextPageToken = helper.EncodePageToken(last.Name, last.ID)
	}
	if len(tenants) == 0 {
		return out, nil
	}
	ids := make([]string, len(tenants))
	for i, t := range tenants {
		ids[i] = t.ID
	}
	counts, err := s.tenants.CountMembers(ctx, ids)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("list tenants: count members: %w", err))
	}
	out.Tenants = make([]output.Tenant, len(tenants))
	for i, t := range tenants {
		out.Tenants[i] = toTenant(t, counts[t.ID])
	}
	return out, nil
}

func toTenant(t model.Tenant, counts model.MemberCounts) output.Tenant {
	return output.Tenant{
		ID:               t.ID,
		Name:             t.Name,
		Status:           string(t.Status),
		TenantAdminCount: counts.Admins,
		MemberCount:      counts.Members,
		CreatedAt:        t.CreatedAt,
	}
}
