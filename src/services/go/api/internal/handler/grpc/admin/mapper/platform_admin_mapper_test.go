package mapper_test

import (
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

func TestToPlatformAdminGranterInput(t *testing.T) {
	type inputCase struct {
		req  *adminv1.GrantPlatformAdminRequest
		want input.PlatformAdminGranter
	}
	tests := map[string]inputCase{
		"every field, the ID in lower case": {req: &adminv1.GrantPlatformAdminRequest{UserId: "0000000A"},
			want: input.PlatformAdminGranter{Token: "tok", UserID: "0000000a"}},
		"no request": {want: input.PlatformAdminGranter{Token: "tok"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToPlatformAdminGranterInput("tok", tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToGrantPlatformAdminResponse(t *testing.T) {
	type responseCase struct {
		out  output.PlatformAdminGranter
		want *adminv1.GrantPlatformAdminResponse
	}
	at := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	tests := map[string]responseCase{
		"every field": {
			out: output.PlatformAdminGranter{User: output.User{ID: "u1", Username: "ann", DisplayName: "Ann",
				Status: "active", PlatformAdmin: true, CreatedAt: at}},
			want: &adminv1.GrantPlatformAdminResponse{User: &adminv1.User{Id: "u1", Username: "ann", DisplayName: "Ann",
				Status: "active", PlatformAdmin: true, CreatedAt: timestamppb.New(at)}},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToGrantPlatformAdminResponse(&tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToPlatformAdminRevokerInput(t *testing.T) {
	type inputCase struct {
		req  *adminv1.RevokePlatformAdminRequest
		want input.PlatformAdminRevoker
	}
	tests := map[string]inputCase{
		"every field, the ID in lower case": {req: &adminv1.RevokePlatformAdminRequest{UserId: "0000000A"},
			want: input.PlatformAdminRevoker{Token: "tok", UserID: "0000000a"}},
		"no request": {want: input.PlatformAdminRevoker{Token: "tok"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToPlatformAdminRevokerInput("tok", tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToRevokePlatformAdminResponse(t *testing.T) {
	type responseCase struct {
		out  output.PlatformAdminRevoker
		want *adminv1.RevokePlatformAdminResponse
	}
	at := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	tests := map[string]responseCase{
		"every field": {
			out: output.PlatformAdminRevoker{User: output.User{ID: "u1", Username: "ann", DisplayName: "Ann",
				Status: "active", CreatedAt: at}},
			want: &adminv1.RevokePlatformAdminResponse{User: &adminv1.User{Id: "u1", Username: "ann", DisplayName: "Ann",
				Status: "active", CreatedAt: timestamppb.New(at)}},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToRevokePlatformAdminResponse(&tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}
