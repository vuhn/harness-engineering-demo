package service

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

const defaultPageSize = 50

// MyTenantListerService implements usecase.MyTenantLister.
type MyTenantListerService struct {
	callers usecasehelper.CallerIdentifier
	tenants gateway.TenantRepository
}

var _ usecase.MyTenantLister = (*MyTenantListerService)(nil)

// NewMyTenantListerService builds the service.
func NewMyTenantListerService(callers usecasehelper.CallerIdentifier, tenants gateway.TenantRepository) *MyTenantListerService {
	return &MyTenantListerService{callers: callers, tenants: tenants}
}

// ListMyTenants implements usecase.MyTenantLister. The one filter on who may see
// a tenant is the caller's ID, which comes from the token.
func (s *MyTenantListerService) ListMyTenants(ctx context.Context, in input.MyTenantLister) (*output.MyTenantLister, error) {
	callerID, err := s.callers.Identify(ctx, in.Token)
	if err != nil {
		return nil, err
	}
	name, id, err := helper.DecodePageToken(in.PageToken)
	if err != nil {
		return nil, err
	}
	size := in.PageSize
	if size == 0 {
		size = defaultPageSize
	}
	// one more than the page says whether there is a next one
	memberships, err := s.tenants.ListActiveTenantsOfUser(ctx, model.ListUserTenantsParams{
		UserID: callerID,
		After:  model.TenantCursor{Name: name, ID: id},
		Limit:  size + 1,
	})
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("list my tenants: %w", err))
	}
	out := &output.MyTenantLister{}
	if len(memberships) > size {
		memberships = memberships[:size]
		last := memberships[size-1]
		out.NextPageToken = helper.EncodePageToken(last.TenantName, last.TenantID)
	}
	for _, m := range memberships {
		out.Tenants = append(out.Tenants, output.MyTenant{ID: m.TenantID, Name: m.TenantName, Role: string(m.Role)})
	}
	return out, nil
}
