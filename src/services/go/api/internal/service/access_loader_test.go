package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

func TestAccessLoader(t *testing.T) {
	type loaderMocks struct {
		work    *gatewaymocks.MockUnitOfWork
		records *gatewaymocks.MockAccessRecordRepository
		writer  *gatewaymocks.MockAccessWriter
	}
	boom := errors.New("boom")
	type loaderCase struct {
		setup   func(m loaderMocks)
		want    *output.AccessLoader
		wantErr error
	}

	// runs the unit of work the way the real one does, under the exclusive lock only
	locked := func(m loaderMocks) *gatewaymocks.MockUnitOfWorkDoCall {
		return m.work.EXPECT().Do(gomock.Any(), model.Locks{Access: model.AccessLockExclusive}, gomock.Any()).DoAndReturn(
			func(ctx context.Context, _ model.Locks, fn func(context.Context, gateway.Repositories) error) error {
				return fn(ctx, gateway.Repositories{AccessRecords: m.records})
			})
	}
	writes := func(tuples ...model.AccessTuple) model.AccessChange { return model.AccessChange{Writes: tuples} }
	tenant := model.TenantAccess{TenantID: "t1", Status: model.TenantActive}
	suspended := model.TenantAccess{TenantID: "t2", Status: model.TenantSuspended}
	admin := model.Membership{TenantID: "t1", UserID: "u2", Role: model.RoleTenantAdmin}
	adminTuple, err := helper.MembershipTuple(admin)
	if err != nil {
		t.Fatal(err)
	}
	custom := model.Membership{TenantID: "t2", UserID: "u3", Role: model.RoleCustom}
	customTuple, err := helper.MembershipTuple(custom)
	if err != nil {
		t.Fatal(err)
	}

	folder := model.ItemAccess{TenantID: "t1", ID: "f1", Kind: model.ItemFolder, OwnerID: "u2"}
	document := model.ItemAccess{TenantID: "t1", ID: "d1", Kind: model.ItemDocument, ParentID: "f1", OwnerID: "u2"}

	tests := map[string]loaderCase{
		"pages until a short one": {
			setup: func(m loaderMocks) {
				gomock.InOrder(
					locked(m),
					m.records.EXPECT().ListPlatformAdminIDs(gomock.Any(), "", 2).Return([]string{"u1"}, nil),
					m.writer.EXPECT().Apply(gomock.Any(), writes(helper.PlatformAdminTuple("u1"))).Return(nil),
					m.records.EXPECT().ListTenantAccess(gomock.Any(), "", 2).Return([]model.TenantAccess{tenant, suspended}, nil),
					m.writer.EXPECT().Apply(gomock.Any(), writes(helper.TenantTuples(tenant)...)).Return(nil),
					m.records.EXPECT().ListTenantAccess(gomock.Any(), "t2", 2).Return(nil, nil),
					m.records.EXPECT().ListMemberships(gomock.Any(), model.MembershipKey{}, 2).Return([]model.Membership{admin, custom}, nil),
					m.writer.EXPECT().Apply(gomock.Any(), writes(*adminTuple, *customTuple)).Return(nil),
					m.records.EXPECT().ListMemberships(gomock.Any(), model.MembershipKey{TenantID: "t2", UserID: "u3"}, 2).Return(nil, nil),
					m.records.EXPECT().ListItemAccess(gomock.Any(), model.ItemKey{}, 2).Return([]model.ItemAccess{folder, document}, nil),
					m.writer.EXPECT().Apply(gomock.Any(), writes(append(helper.ItemTuples(folder), helper.ItemTuples(document)...)...)).Return(nil),
					m.records.EXPECT().ListItemAccess(gomock.Any(), model.ItemKey{TenantID: "t1", ID: "d1"}, 2).Return(nil, nil),
				)
			},
			want: &output.AccessLoader{PlatformAdmins: 1, Tenants: 2, Memberships: 2, Items: 2, Tuples: 9},
		},
		"platform admins over two pages": {
			setup: func(m loaderMocks) {
				gomock.InOrder(
					locked(m),
					m.records.EXPECT().ListPlatformAdminIDs(gomock.Any(), "", 2).Return([]string{"u1", "u2"}, nil),
					m.writer.EXPECT().Apply(gomock.Any(), writes(helper.PlatformAdminTuple("u1"), helper.PlatformAdminTuple("u2"))).Return(nil),
					m.records.EXPECT().ListPlatformAdminIDs(gomock.Any(), "u2", 2).Return([]string{"u3"}, nil),
					m.writer.EXPECT().Apply(gomock.Any(), writes(helper.PlatformAdminTuple("u3"))).Return(nil),
					m.records.EXPECT().ListTenantAccess(gomock.Any(), "", 2).Return(nil, nil),
					m.records.EXPECT().ListMemberships(gomock.Any(), model.MembershipKey{}, 2).Return(nil, nil),
					m.records.EXPECT().ListItemAccess(gomock.Any(), model.ItemKey{}, 2).Return(nil, nil),
				)
			},
			want: &output.AccessLoader{PlatformAdmins: 3, Tuples: 3},
		},
		"a failed read stops the load": {
			setup: func(m loaderMocks) {
				gomock.InOrder(
					locked(m),
					m.records.EXPECT().ListPlatformAdminIDs(gomock.Any(), "", 2).Return(nil, boom),
				)
			},
			wantErr: boom,
		},
		"a failed read of the items stops the load": {
			setup: func(m loaderMocks) {
				gomock.InOrder(
					locked(m),
					m.records.EXPECT().ListPlatformAdminIDs(gomock.Any(), "", 2).Return(nil, nil),
					m.records.EXPECT().ListTenantAccess(gomock.Any(), "", 2).Return(nil, nil),
					m.records.EXPECT().ListMemberships(gomock.Any(), model.MembershipKey{}, 2).Return(nil, nil),
					m.records.EXPECT().ListItemAccess(gomock.Any(), model.ItemKey{}, 2).Return(nil, boom),
				)
			},
			wantErr: boom,
		},
		"a failed write stops the load": {
			setup: func(m loaderMocks) {
				gomock.InOrder(
					locked(m),
					m.records.EXPECT().ListPlatformAdminIDs(gomock.Any(), "", 2).Return([]string{"u1"}, nil),
					m.writer.EXPECT().Apply(gomock.Any(), writes(helper.PlatformAdminTuple("u1"))).Return(boom),
				)
			},
			wantErr: boom,
		},
		"no lock, no read": {
			setup: func(m loaderMocks) {
				m.work.EXPECT().Do(gomock.Any(), model.Locks{Access: model.AccessLockExclusive}, gomock.Any()).Return(boom)
			},
			wantErr: boom,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := loaderMocks{
				work:    gatewaymocks.NewMockUnitOfWork(ctrl),
				records: gatewaymocks.NewMockAccessRecordRepository(ctrl),
				writer:  gatewaymocks.NewMockAccessWriter(ctrl),
			}
			tc.setup(m)
			got, err := service.NewAccessLoaderService(m.work, m.writer, 2).LoadAccess(context.Background(), input.AccessLoader{})
			// a failure is unavailable and keeps what the store said
			if diff := cmp.Diff(tc.want, got); diff != "" || !errors.Is(err, tc.wantErr) || errors.Is(err, apperror.ErrUnavailable) != (tc.wantErr != nil) {
				t.Errorf("LoadAccess (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}
