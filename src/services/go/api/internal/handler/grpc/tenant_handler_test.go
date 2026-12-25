package grpchandler_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	grpchandler "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	validatormocks "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	usecasemocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

func TestListMyTenants(t *testing.T) {
	type listMocks struct {
		validator *validatormocks.MockValidator
		lister    *usecasemocks.MockMyTenantLister
	}
	type listCase struct {
		setup   func(m listMocks)
		want    *apiv1.ListMyTenantsResponse
		wantErr error
	}
	in := input.MyTenantLister{Token: "tok", PageSize: 3}
	tests := map[string]listCase{
		"ok": {want: &apiv1.ListMyTenantsResponse{NextPageToken: "n"}, setup: func(m listMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.lister.EXPECT().ListMyTenants(gomock.Any(), in).Return(&output.MyTenantLister{NextPageToken: "n"}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m listMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrUnauthenticated, setup: func(m listMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.lister.EXPECT().ListMyTenants(gomock.Any(), in).Return(nil, apperror.ErrUnauthenticated)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := listMocks{validator: validatormocks.NewMockValidator(ctrl), lister: usecasemocks.NewMockMyTenantLister(ctrl)}
			tc.setup(m)
			ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer tok"))

			res, err := grpchandler.NewTenantHandler(m.lister, m.validator).ListMyTenants(ctx, &apiv1.ListMyTenantsRequest{PageSize: 3})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("ListMyTenants = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

// The rules declared on the input, as the validator the server injects reads them.
func TestTenantInputRules(t *testing.T) {
	type ruleCase struct {
		in      input.MyTenantLister
		wantErr error
	}
	tests := map[string]ruleCase{
		"nothing set":          {},
		"the largest page":     {in: input.MyTenantLister{PageSize: 100, PageToken: strings.Repeat("a", 2048)}},
		"a page of 101":        {in: input.MyTenantLister{PageSize: 101}, wantErr: apperror.ErrInvalidInput},
		"a negative page":      {in: input.MyTenantLister{PageSize: -1}, wantErr: apperror.ErrInvalidInput},
		"a page token of 2049": {in: input.MyTenantLister{PageToken: strings.Repeat("a", 2049)}, wantErr: apperror.ErrInvalidInput},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if err := helper.NewStructValidator().Validate(context.Background(), tc.in); !errors.Is(err, tc.wantErr) {
				t.Errorf("Validate = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
