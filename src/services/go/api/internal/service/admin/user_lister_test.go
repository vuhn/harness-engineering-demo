package admin_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	adminservice "github.com/vuhn/harness-engineering-demo/api/internal/service/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper/mocks"
)

func TestListUsers(t *testing.T) {
	type listMocks struct {
		auth  *helpermocks.MockAuthorizer
		users *gatewaymocks.MockUserRepository
	}
	type listCase struct {
		in      input.UserLister
		setup   func(m listMocks)
		want    *output.UserLister
		wantErr error
	}
	const (
		key = model.PermissionPlatformUserList
		id1 = "00000001-0000-4000-8000-000000000001"
		id2 = "00000001-0000-4000-8000-000000000002"
	)
	boom := errors.New("boom")
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	ann := model.User{CreatedAt: at, ID: id1, Username: "ann", DisplayName: "Ann", Status: model.UserActive, PlatformAdmin: true}
	ben := model.User{ID: id2, Username: "ben", DisplayName: "Ben", Status: model.UserDeactivated}
	annOut := output.User{CreatedAt: at, ID: id1, Username: "ann", DisplayName: "Ann", Status: "active", PlatformAdmin: true}
	benOut := output.User{ID: id2, Username: "ben", DisplayName: "Ben", Status: "deactivated"}
	only := true
	allow := func(m listMocks) *helpermocks.MockAuthorizerAuthorizeCall {
		return m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("u", nil)
	}

	tests := map[string]listCase{
		"denied reads nothing": {in: input.UserLister{Token: "tok"}, wantErr: apperror.ErrPermissionDenied, setup: func(m listMocks) {
			m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("", apperror.ErrPermissionDenied)
		}},
		// checked after the permission, and before anything is read
		"a bad page token": {in: input.UserLister{Token: "tok", PageToken: "x"}, wantErr: apperror.ErrInvalidInput,
			setup: func(m listMocks) { allow(m) }},
		"one page of 50 by default": {in: input.UserLister{Token: "tok"}, want: &output.UserLister{Users: []output.User{annOut, benOut}},
			setup: func(m listMocks) {
				gomock.InOrder(allow(m),
					m.users.EXPECT().ListUsers(gomock.Any(), model.ListUsersParams{Limit: 51}).Return([]model.User{ann, ben}, nil))
			}},
		"the next page": {
			in:   input.UserLister{Token: "tok", Query: "n", PlatformAdmin: &only, PageSize: 1, PageToken: helper.EncodePageToken("aaa", id2)},
			want: &output.UserLister{Users: []output.User{annOut}, NextPageToken: helper.EncodePageToken("ann", id1)},
			setup: func(m listMocks) {
				allow(m)
				m.users.EXPECT().ListUsers(gomock.Any(), model.ListUsersParams{Query: "n", PlatformAdmin: &only, AfterUsername: "aaa", Limit: 2}).
					Return([]model.User{ann, ben}, nil)
			}},
		"nobody": {in: input.UserLister{Token: "tok"}, want: &output.UserLister{}, setup: func(m listMocks) {
			allow(m)
			m.users.EXPECT().ListUsers(gomock.Any(), model.ListUsersParams{Limit: 51}).Return(nil, nil)
		}},
		"the store fails": {in: input.UserLister{Token: "tok"}, wantErr: apperror.ErrUnavailable, setup: func(m listMocks) {
			allow(m)
			m.users.EXPECT().ListUsers(gomock.Any(), model.ListUsersParams{Limit: 51}).Return(nil, boom)
		}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := listMocks{auth: helpermocks.NewMockAuthorizer(ctrl), users: gatewaymocks.NewMockUserRepository(ctrl)}
			tc.setup(m)

			out, err := adminservice.NewUserListerService(m.auth, m.users).ListUsers(context.Background(), tc.in)

			if diff := cmp.Diff(tc.want, out); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("ListUsers (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}
