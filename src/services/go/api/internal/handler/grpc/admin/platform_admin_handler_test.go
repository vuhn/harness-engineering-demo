package admin_test

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	usecasemocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

func TestGrantPlatformAdmin(t *testing.T) {
	type grantMocks struct {
		validator *helpermocks.MockValidator
		usecase   *usecasemocks.MockPlatformAdminGranter
	}
	type grantCase struct {
		setup   func(m grantMocks)
		wantID  string
		wantErr error
	}
	in := input.PlatformAdminGranter{Token: "tok", UserID: "u1"}
	tests := map[string]grantCase{
		"ok": {wantID: "u1", setup: func(m grantMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().GrantPlatformAdmin(gomock.Any(), in).
					Return(&output.PlatformAdminGranter{User: output.User{ID: "u1"}}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m grantMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m grantMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().GrantPlatformAdmin(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := grantMocks{validator: helpermocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockPlatformAdminGranter(ctrl)}
			tc.setup(m)

			res, err := admin.NewPlatformAdminHandler(admin.PlatformAdminUseCases{Granter: m.usecase}, m.validator).
				GrantPlatformAdmin(bearer(), &adminv1.GrantPlatformAdminRequest{UserId: "u1"})

			if !errors.Is(err, tc.wantErr) || res.GetUser().GetId() != tc.wantID {
				t.Errorf("GrantPlatformAdmin = %v, %v, want %q, %v", res, err, tc.wantID, tc.wantErr)
			}
		})
	}
}

func TestRevokePlatformAdmin(t *testing.T) {
	type revokeMocks struct {
		validator *helpermocks.MockValidator
		usecase   *usecasemocks.MockPlatformAdminRevoker
	}
	type revokeCase struct {
		setup   func(m revokeMocks)
		wantID  string
		wantErr error
	}
	in := input.PlatformAdminRevoker{Token: "tok", UserID: "u1"}
	tests := map[string]revokeCase{
		"ok": {wantID: "u1", setup: func(m revokeMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().RevokePlatformAdmin(gomock.Any(), in).
					Return(&output.PlatformAdminRevoker{User: output.User{ID: "u1"}}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m revokeMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrLastPlatformAdmin, setup: func(m revokeMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().RevokePlatformAdmin(gomock.Any(), in).Return(nil, apperror.ErrLastPlatformAdmin)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := revokeMocks{validator: helpermocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockPlatformAdminRevoker(ctrl)}
			tc.setup(m)

			res, err := admin.NewPlatformAdminHandler(admin.PlatformAdminUseCases{Revoker: m.usecase}, m.validator).
				RevokePlatformAdmin(bearer(), &adminv1.RevokePlatformAdminRequest{UserId: "u1"})

			if !errors.Is(err, tc.wantErr) || res.GetUser().GetId() != tc.wantID {
				t.Errorf("RevokePlatformAdmin = %v, %v, want %q, %v", res, err, tc.wantID, tc.wantErr)
			}
		})
	}
}
