package admin_test

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/proto"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	usecasemocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

func TestAddMember(t *testing.T) {
	type addMemberMocks struct {
		validator *helpermocks.MockValidator
		usecase   *usecasemocks.MockMemberAdder
	}
	type addMemberCase struct {
		setup   func(m addMemberMocks)
		want    *adminv1.AddMemberResponse
		wantErr error
	}
	in := input.MemberAdder{Token: "tok", TenantID: "t1", UserID: "u1", Role: "member"}
	tests := map[string]addMemberCase{
		"ok": {want: &adminv1.AddMemberResponse{Member: &adminv1.Member{UserId: "u1"}}, setup: func(m addMemberMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().AddMember(gomock.Any(), in).Return(&output.MemberAdder{Member: output.Member{UserID: "u1"}}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m addMemberMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m addMemberMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().AddMember(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := addMemberMocks{validator: helpermocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockMemberAdder(ctrl)}
			tc.setup(m)

			res, err := admin.NewMembershipHandler(admin.MembershipUseCases{Adder: m.usecase}, m.validator).
				AddMember(bearer(), &adminv1.AddMemberRequest{TenantId: "t1", UserId: "u1", Role: "member"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("AddMember = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestChangeMemberRole(t *testing.T) {
	type changeMemberRoleMocks struct {
		validator *helpermocks.MockValidator
		usecase   *usecasemocks.MockMemberRoleChanger
	}
	type changeMemberRoleCase struct {
		setup   func(m changeMemberRoleMocks)
		want    *adminv1.ChangeMemberRoleResponse
		wantErr error
	}
	in := input.MemberRoleChanger{Token: "tok", TenantID: "t1", UserID: "u1", Role: "member"}
	tests := map[string]changeMemberRoleCase{
		"ok": {want: &adminv1.ChangeMemberRoleResponse{Member: &adminv1.Member{UserId: "u1"}}, setup: func(m changeMemberRoleMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().ChangeMemberRole(gomock.Any(), in).Return(&output.MemberRoleChanger{Member: output.Member{UserID: "u1"}}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m changeMemberRoleMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m changeMemberRoleMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().ChangeMemberRole(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := changeMemberRoleMocks{validator: helpermocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockMemberRoleChanger(ctrl)}
			tc.setup(m)

			res, err := admin.NewMembershipHandler(admin.MembershipUseCases{Changer: m.usecase}, m.validator).
				ChangeMemberRole(bearer(), &adminv1.ChangeMemberRoleRequest{TenantId: "t1", UserId: "u1", Role: "member"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("ChangeMemberRole = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestRemoveMember(t *testing.T) {
	type removeMemberMocks struct {
		validator *helpermocks.MockValidator
		usecase   *usecasemocks.MockMemberRemover
	}
	type removeMemberCase struct {
		setup   func(m removeMemberMocks)
		want    *adminv1.RemoveMemberResponse
		wantErr error
	}
	in := input.MemberRemover{Token: "tok", TenantID: "t1", UserID: "u1"}
	tests := map[string]removeMemberCase{
		"ok": {want: &adminv1.RemoveMemberResponse{}, setup: func(m removeMemberMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().RemoveMember(gomock.Any(), in).Return(nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m removeMemberMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m removeMemberMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().RemoveMember(gomock.Any(), in).Return(apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := removeMemberMocks{validator: helpermocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockMemberRemover(ctrl)}
			tc.setup(m)

			res, err := admin.NewMembershipHandler(admin.MembershipUseCases{Remover: m.usecase}, m.validator).
				RemoveMember(bearer(), &adminv1.RemoveMemberRequest{TenantId: "t1", UserId: "u1"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("RemoveMember = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}
