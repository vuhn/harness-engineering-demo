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
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper/mocks"
)

func TestEditUser(t *testing.T) {
	type editMocks struct {
		auth       *helpermocks.MockAuthorizer
		users      *gatewaymocks.MockUserRepository
		activities *gatewaymocks.MockActivityRecorder
	}
	type editCase struct {
		setup   func(m editMocks)
		want    *output.UserEditor
		wantErr error
	}
	const key = model.PermissionPlatformUserEdit
	boom := errors.New("boom")
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	ann := &model.User{CreatedAt: at, ID: "u9", Username: "ann", DisplayName: "New", Status: model.UserDeactivated, PlatformAdmin: true}
	allow := func(m editMocks) {
		m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("actor", nil)
	}

	tests := map[string]editCase{
		"denied writes nothing": {wantErr: apperror.ErrPermissionDenied, setup: func(m editMocks) {
			m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("", apperror.ErrPermissionDenied)
		}},
		"renamed, then recorded": {
			want: &output.UserEditor{User: output.User{CreatedAt: at, ID: "u9", Username: "ann", DisplayName: "New", Status: "deactivated", PlatformAdmin: true}},
			setup: func(m editMocks) {
				gomock.InOrder(
					m.auth.EXPECT().Authorize(gomock.Any(), "tok", key, model.PlatformObject).Return("actor", nil),
					m.users.EXPECT().RenameUser(gomock.Any(), "u9", "New").Return(ann, nil),
					m.activities.EXPECT().Record(gomock.Any(), model.Activity{ActorID: "actor", Action: model.ActionUserEdit, TargetID: "u9"}),
				)
			}},
		"unknown records nothing": {wantErr: apperror.ErrNotFound, setup: func(m editMocks) {
			allow(m)
			m.users.EXPECT().RenameUser(gomock.Any(), "u9", "New").Return(nil, nil)
		}},
		"the store fails": {wantErr: apperror.ErrUnavailable, setup: func(m editMocks) {
			allow(m)
			m.users.EXPECT().RenameUser(gomock.Any(), "u9", "New").Return(nil, boom)
		}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := editMocks{auth: helpermocks.NewMockAuthorizer(ctrl), users: gatewaymocks.NewMockUserRepository(ctrl),
				activities: gatewaymocks.NewMockActivityRecorder(ctrl)}
			tc.setup(m)

			out, err := adminservice.NewUserEditorService(m.auth, m.users, m.activities).
				EditUser(context.Background(), input.UserEditor{Token: "tok", UserID: "u9", DisplayName: "New"})

			if diff := cmp.Diff(tc.want, out); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("EditUser (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}
