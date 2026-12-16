package admin_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	usecasemocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// bearer is the context of a call that carries the token "tok".
func bearer() context.Context {
	return metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer tok"))
}

func TestListTenants(t *testing.T) {
	type listMocks struct {
		validator *helpermocks.MockValidator
		lister    *usecasemocks.MockTenantLister
	}
	type listCase struct {
		setup   func(m listMocks)
		want    *adminv1.ListTenantsResponse
		wantErr error
	}
	in := input.TenantLister{Token: "tok", PageSize: 3}
	tests := map[string]listCase{
		"ok": {want: &adminv1.ListTenantsResponse{NextPageToken: "n"}, setup: func(m listMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.lister.EXPECT().ListTenants(gomock.Any(), in).Return(&output.TenantLister{NextPageToken: "n"}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m listMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrPermissionDenied, setup: func(m listMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.lister.EXPECT().ListTenants(gomock.Any(), in).Return(nil, apperror.ErrPermissionDenied)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := listMocks{validator: helpermocks.NewMockValidator(ctrl), lister: usecasemocks.NewMockTenantLister(ctrl)}
			tc.setup(m)

			res, err := admin.NewTenantHandler(admin.TenantUseCases{Lister: m.lister}, m.validator).ListTenants(bearer(), &adminv1.ListTenantsRequest{PageSize: 3})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("ListTenants = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestGetTenant(t *testing.T) {
	type viewMocks struct {
		validator *helpermocks.MockValidator
		viewer    *usecasemocks.MockTenantViewer
	}
	type viewCase struct {
		setup   func(m viewMocks)
		want    *adminv1.GetTenantResponse
		wantErr error
	}
	in := input.TenantViewer{Token: "tok", TenantID: "t1"}
	tests := map[string]viewCase{
		"ok": {want: &adminv1.GetTenantResponse{Tenant: &adminv1.Tenant{Id: "t1", CreatedAt: timestamppb.New(time.Time{})}, AssistantEnabled: true},
			setup: func(m viewMocks) {
				gomock.InOrder(
					m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
					m.viewer.EXPECT().GetTenant(gomock.Any(), in).
						Return(&output.TenantViewer{Tenant: output.Tenant{ID: "t1"}, AssistantEnabled: true}, nil),
				)
			}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m viewMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m viewMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.viewer.EXPECT().GetTenant(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := viewMocks{validator: helpermocks.NewMockValidator(ctrl), viewer: usecasemocks.NewMockTenantViewer(ctrl)}
			tc.setup(m)

			res, err := admin.NewTenantHandler(admin.TenantUseCases{Viewer: m.viewer}, m.validator).
				GetTenant(bearer(), &adminv1.GetTenantRequest{TenantId: "t1"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("GetTenant = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestCreateTenant(t *testing.T) {
	type createMocks struct {
		validator *helpermocks.MockValidator
		creator   *usecasemocks.MockTenantCreator
	}
	type createCase struct {
		setup   func(m createMocks)
		want    *adminv1.CreateTenantResponse
		wantErr error
	}
	in := input.TenantCreator{Token: "tok", Name: "New", AdminUserID: "u9"}
	tests := map[string]createCase{
		"ok": {want: &adminv1.CreateTenantResponse{Tenant: &adminv1.Tenant{Id: "t9", CreatedAt: timestamppb.New(time.Time{})}},
			setup: func(m createMocks) {
				gomock.InOrder(
					m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
					m.creator.EXPECT().CreateTenant(gomock.Any(), in).
						Return(&output.TenantCreator{Tenant: output.Tenant{ID: "t9"}}, nil),
				)
			}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m createMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrUserDeactivated, setup: func(m createMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.creator.EXPECT().CreateTenant(gomock.Any(), in).Return(nil, apperror.ErrUserDeactivated)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := createMocks{validator: helpermocks.NewMockValidator(ctrl), creator: usecasemocks.NewMockTenantCreator(ctrl)}
			tc.setup(m)

			res, err := admin.NewTenantHandler(admin.TenantUseCases{Creator: m.creator}, m.validator).
				CreateTenant(bearer(), &adminv1.CreateTenantRequest{Name: "New", AdminUserId: "u9"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("CreateTenant = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestRenameTenant(t *testing.T) {
	type renameTenantMocks struct {
		validator *helpermocks.MockValidator
		usecase   *usecasemocks.MockTenantRenamer
	}
	type renameTenantCase struct {
		setup   func(m renameTenantMocks)
		want    *adminv1.RenameTenantResponse
		wantErr error
	}
	in := input.TenantRenamer{Token: "tok", TenantID: "t1", Name: "New"}
	tests := map[string]renameTenantCase{
		"ok": {want: &adminv1.RenameTenantResponse{Tenant: &adminv1.Tenant{Id: "t1", CreatedAt: timestamppb.New(time.Time{})}}, setup: func(m renameTenantMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().RenameTenant(gomock.Any(), in).Return(&output.TenantRenamer{Tenant: output.Tenant{ID: "t1"}}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m renameTenantMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m renameTenantMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().RenameTenant(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := renameTenantMocks{validator: helpermocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockTenantRenamer(ctrl)}
			tc.setup(m)

			res, err := admin.NewTenantHandler(admin.TenantUseCases{Renamer: m.usecase}, m.validator).
				RenameTenant(bearer(), &adminv1.RenameTenantRequest{TenantId: "t1", Name: "New"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("RenameTenant = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestSetTenantAssistant(t *testing.T) {
	type setTenantAssistantMocks struct {
		validator *helpermocks.MockValidator
		usecase   *usecasemocks.MockTenantAssistantSetter
	}
	type setTenantAssistantCase struct {
		setup   func(m setTenantAssistantMocks)
		want    *adminv1.SetTenantAssistantResponse
		wantErr error
	}
	in := input.TenantAssistantSetter{Token: "tok", TenantID: "t1", Enabled: true}
	tests := map[string]setTenantAssistantCase{
		"ok": {want: &adminv1.SetTenantAssistantResponse{Tenant: &adminv1.Tenant{Id: "t1", CreatedAt: timestamppb.New(time.Time{})}}, setup: func(m setTenantAssistantMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().SetTenantAssistant(gomock.Any(), in).Return(&output.TenantAssistantSetter{Tenant: output.Tenant{ID: "t1"}}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m setTenantAssistantMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m setTenantAssistantMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().SetTenantAssistant(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := setTenantAssistantMocks{validator: helpermocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockTenantAssistantSetter(ctrl)}
			tc.setup(m)

			res, err := admin.NewTenantHandler(admin.TenantUseCases{AssistantSetter: m.usecase}, m.validator).
				SetTenantAssistant(bearer(), &adminv1.SetTenantAssistantRequest{TenantId: "t1", Enabled: true})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("SetTenantAssistant = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}
