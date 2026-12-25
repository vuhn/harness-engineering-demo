package mapper_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

func TestToMyTenantListerInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *apiv1.ListMyTenantsRequest
		want  input.MyTenantLister
	}
	tests := map[string]inputCase{
		"every field": {token: "t", req: &apiv1.ListMyTenantsRequest{PageSize: 7, PageToken: "p"},
			want: input.MyTenantLister{Token: "t", PageSize: 7, PageToken: "p"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToMyTenantListerInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToListMyTenantsResponse(t *testing.T) {
	type responseCase struct {
		out  *output.MyTenantLister
		want *apiv1.ListMyTenantsResponse
	}
	tests := map[string]responseCase{
		"every field": {
			out: &output.MyTenantLister{NextPageToken: "n", Tenants: []output.MyTenant{{ID: "t1", Name: "Acme", Role: "member"}}},
			want: &apiv1.ListMyTenantsResponse{NextPageToken: "n",
				Tenants: []*apiv1.MyTenant{{Id: "t1", Name: "Acme", Role: "member"}}},
		},
		"empty": {out: &output.MyTenantLister{}, want: &apiv1.ListMyTenantsResponse{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToListMyTenantsResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}
