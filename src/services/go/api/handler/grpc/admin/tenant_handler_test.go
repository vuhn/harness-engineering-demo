package admin_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	"github.com/vuhn/harness-engineering-demo/api/handler/grpc/admin"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/handler/grpc/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/input"
	usecasemocks "github.com/vuhn/harness-engineering-demo/api/usecase/admin/mocks"
	"github.com/vuhn/harness-engineering-demo/api/usecase/admin/output"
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

			res, err := admin.NewTenantHandler(m.lister, m.validator).ListTenants(bearer(), &adminv1.ListTenantsRequest{PageSize: 3})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("ListTenants = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}
