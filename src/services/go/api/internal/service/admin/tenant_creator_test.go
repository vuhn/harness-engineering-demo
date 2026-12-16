package admin_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/admin"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

func TestCreateTenant(t *testing.T) {
	type createCase struct {
		setup    func(m *writeMocks)
		want     *output.TenantCreator
		wantSent *model.AccessChange
		wantErr  error
	}
	locks := model.Locks{Access: model.AccessLockShared}
	params := model.CreateTenantParams{Name: "New", AdminUserID: "u9"}
	active := &model.User{ID: "u9", Status: model.UserActive}
	object := model.Object{Type: model.ObjectTenant, ID: "t9"}
	begin := func(m *writeMocks) {
		m.allow(model.PermissionPlatformTenantCreate)
		m.write(locks)
	}
	tests := map[string]createCase{
		"created": {
			setup: func(m *writeMocks) {
				begin(m)
				m.users.EXPECT().FindUserByID(gomock.Any(), "u9").Return(active, nil)
				m.tenants.EXPECT().CreateTenant(gomock.Any(), params).
					Return(&model.Tenant{ID: "t9", Name: "New", Status: model.TenantActive}, nil)
				m.activities.EXPECT().Record(gomock.Any(), model.Activity{ActorID: "actor",
					Action: model.ActionTenantCreate, TargetID: "t9", TenantID: "t9"})
			},
			want: &output.TenantCreator{Tenant: output.Tenant{ID: "t9", Name: "New", Status: "active",
				TenantAdminCount: 1, MemberCount: 1}},
			wantSent: &model.AccessChange{Writes: []model.AccessTuple{
				{EveryUser: true, Relation: model.RelationActive, Object: object},
				{UserID: "u9", Relation: model.RelationTenantAdmin, Object: object},
			}},
		},
		"refused before anything": {wantErr: apperror.ErrPermissionDenied, setup: func(m *writeMocks) {
			m.authorizer.EXPECT().Authorize(gomock.Any(), "token", model.PermissionPlatformTenantCreate, model.PlatformObject).
				Return("", apperror.ErrPermissionDenied)
		}},
		"unknown admin user": {wantErr: apperror.ErrNotFound, setup: func(m *writeMocks) {
			begin(m)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u9").Return(nil, nil)
		}},
		"deactivated admin user": {wantErr: apperror.ErrUserDeactivated, setup: func(m *writeMocks) {
			begin(m)
			m.users.EXPECT().FindUserByID(gomock.Any(), "u9").Return(&model.User{ID: "u9", Status: model.UserDeactivated}, nil)
		}},
		"the guard fails": {wantErr: apperror.ErrUnavailable, setup: func(m *writeMocks) {
			m.allow(model.PermissionPlatformTenantCreate)
			m.guard.EXPECT().Write(gomock.Any(), locks, gomock.Any()).Return(apperror.ErrUnavailable.WithCause(errors.New("down")))
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m := newWriteMocks(gomock.NewController(t))
			tc.setup(m)

			got, err := admin.NewTenantCreatorService(m.authorizer, m.guard, m.activities).
				CreateTenant(context.Background(), input.TenantCreator{Token: "token", Name: "New", AdminUserID: "u9"})

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("error = %v, want %v", err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("output (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.wantSent, m.sent); diff != "" {
				t.Errorf("tuples (-want +got):\n%s", diff)
			}
		})
	}
}
