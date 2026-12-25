package mapper

import (
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// ToMyTenantListerInput maps the request and the caller's token to the usecase input.
func ToMyTenantListerInput(token string, req *apiv1.ListMyTenantsRequest) input.MyTenantLister {
	return input.MyTenantLister{Token: token, PageSize: int(req.GetPageSize()), PageToken: req.GetPageToken()}
}

// ToListMyTenantsResponse maps the usecase output to the response.
func ToListMyTenantsResponse(out *output.MyTenantLister) *apiv1.ListMyTenantsResponse {
	res := &apiv1.ListMyTenantsResponse{NextPageToken: out.NextPageToken}
	for _, t := range out.Tenants {
		res.Tenants = append(res.Tenants, &apiv1.MyTenant{Id: t.ID, Name: t.Name, Role: t.Role})
	}
	return res
}
