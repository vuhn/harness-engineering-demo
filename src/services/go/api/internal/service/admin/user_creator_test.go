package admin_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/status"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	adminservice "github.com/vuhn/harness-engineering-demo/api/internal/service/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper/mocks"
)

func TestCreateUser(t *testing.T) {
	type createMocks struct {
		auth       *helpermocks.MockAuthorizer
		passwords  *gatewaymocks.MockPasswordHasher
		users      *gatewaymocks.MockUserRepository
		activities *gatewaymocks.MockActivityRecorder
	}
	type createCase struct {
		setup   func(m createMocks)
		want    *output.UserCreator
		wantErr error
		wantMsg string
	}
	const key = model.PermissionPlatformUserCreate
	boom := errors.New("boom")
	params := model.CreateUserParams{Username: "Ann", DisplayName: "Ann A", PasswordHash: "h"}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	created := &model.User{CreatedAt: at, ID: "u9", Username: "Ann", DisplayName: "Ann A", Status: model.UserActive}
	allowAndHash := func(m createMocks) {
		m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("actor", nil)
		m.passwords.EXPECT().Hash(gomock.Any(), "a long password").Return("h", nil)
	}

	tests := map[string]createCase{
		"denied hashes and writes nothing": {wantErr: apperror.ErrPermissionDenied, wantMsg: "permission denied",
			setup: func(m createMocks) {
				m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("", apperror.ErrPermissionDenied)
			}},
		"created, then recorded": {want: &output.UserCreator{User: output.User{CreatedAt: at, ID: "u9", Username: "Ann", DisplayName: "Ann A", Status: "active"}},
			setup: func(m createMocks) {
				gomock.InOrder(
					m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("actor", nil),
					m.passwords.EXPECT().Hash(gomock.Any(), "a long password").Return("h", nil),
					m.users.EXPECT().CreateUser(gomock.Any(), params).Return(created, nil),
					m.activities.EXPECT().Record(gomock.Any(), model.Activity{ActorID: "actor", Action: model.ActionUserCreate, TargetID: "u9"}),
				)
			}},
		"taken username records nothing": {wantErr: apperror.ErrAlreadyExists, wantMsg: "username is already taken",
			setup: func(m createMocks) {
				allowAndHash(m)
				m.users.EXPECT().CreateUser(gomock.Any(), params).Return(nil, nil)
			}},
		"hashing fails": {wantErr: apperror.ErrUnavailable, wantMsg: "unavailable", setup: func(m createMocks) {
			m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("actor", nil)
			m.passwords.EXPECT().Hash(gomock.Any(), "a long password").Return("", boom)
		}},
		"the store fails": {wantErr: apperror.ErrUnavailable, wantMsg: "unavailable", setup: func(m createMocks) {
			allowAndHash(m)
			m.users.EXPECT().CreateUser(gomock.Any(), params).Return(nil, boom)
		}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := createMocks{auth: helpermocks.NewMockAuthorizer(ctrl), passwords: gatewaymocks.NewMockPasswordHasher(ctrl),
				users: gatewaymocks.NewMockUserRepository(ctrl), activities: gatewaymocks.NewMockActivityRecorder(ctrl)}
			tc.setup(m)

			out, err := adminservice.NewUserCreatorService(m.auth, m.passwords, m.users, m.activities).CreateUser(context.Background(),
				input.UserCreator{Token: "tok", Username: "Ann", DisplayName: "Ann A", Password: "a long password"})

			if diff := cmp.Diff(tc.want, out); diff != "" || !errors.Is(err, tc.wantErr) || message(err) != tc.wantMsg {
				t.Errorf("CreateUser (-want +got):\n%s\nerror = %v %q, want %v %q", diff, err, message(err), tc.wantErr, tc.wantMsg)
			}
		})
	}
}

// message is what the caller is shown; empty without an error.
func message(err error) string {
	if err == nil {
		return ""
	}
	var shown interface{ GRPCStatus() *status.Status }
	if !errors.As(err, &shown) {
		return ""
	}
	return shown.GRPCStatus().Message()
}
