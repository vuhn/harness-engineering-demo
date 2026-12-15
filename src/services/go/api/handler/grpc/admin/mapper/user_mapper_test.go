package mapper_test

import (
	"reflect"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/admin/mapper"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

func TestToUserListerInput(t *testing.T) {
	type mapCase struct {
		req  *adminv1.ListUsersRequest
		want input.UserLister
	}
	no := false
	tests := map[string]mapCase{
		"every field": {req: &adminv1.ListUsersRequest{Query: "q", PlatformAdmin: &no, PageSize: 3, PageToken: "p"},
			want: input.UserLister{Token: "tok", Query: "q", PlatformAdmin: &no, PageSize: 3, PageToken: "p"}},
		"empty": {req: &adminv1.ListUsersRequest{}, want: input.UserLister{Token: "tok"}},
		"nil":   {want: input.UserLister{Token: "tok"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToUserListerInput("tok", tc.req); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ToUserListerInput = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToListUsersResponse(t *testing.T) {
	type mapCase struct {
		out  *output.UserLister
		want *adminv1.ListUsersResponse
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tests := map[string]mapCase{
		"every field": {
			out: &output.UserLister{NextPageToken: "n", Users: []output.User{
				{ID: "u1", Username: "ann", DisplayName: "Ann", Status: "active", PlatformAdmin: true, CreatedAt: at}}},
			want: &adminv1.ListUsersResponse{NextPageToken: "n", Users: []*adminv1.User{
				{Id: "u1", Username: "ann", DisplayName: "Ann", Status: "active", PlatformAdmin: true, CreatedAt: timestamppb.New(at)}}},
		},
		"empty": {out: &output.UserLister{}, want: &adminv1.ListUsersResponse{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToListUsersResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("ToListUsersResponse = %v, want %v", got, tc.want)
			}
		})
	}
}
