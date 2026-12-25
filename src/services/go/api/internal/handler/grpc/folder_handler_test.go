package grpchandler_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	grpchandler "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	validatormocks "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	usecasemocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// the zero times of the usecase are the zero times on the wire
var (
	describedFolder = output.Folder{ID: "f1", Name: "Plans"}
	sentFolder      = &apiv1.Folder{Id: "f1", Name: "Plans", Owner: &apiv1.UserRef{},
		CreatedAt: timestamppb.New(time.Time{}), UpdatedAt: timestamppb.New(time.Time{})}
)

func bearer() context.Context {
	return metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer tok"))
}

func TestListTopFolders(t *testing.T) {
	type callMocks struct {
		validator *validatormocks.MockValidator
		usecase   *usecasemocks.MockTopFolderLister
	}
	type callCase struct {
		setup   func(m callMocks)
		want    *apiv1.ListTopFoldersResponse
		wantErr error
	}
	in := input.TopFolderLister{Token: "tok", TenantID: "t1", PageSize: 3}
	tests := map[string]callCase{
		"ok": {want: &apiv1.ListTopFoldersResponse{NextPageToken: "n"}, setup: func(m callMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().ListTopFolders(gomock.Any(), in).Return(&output.TopFolderLister{NextPageToken: "n"}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().ListTopFolders(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := callMocks{validator: validatormocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockTopFolderLister(ctrl)}
			tc.setup(m)

			res, err := grpchandler.NewFolderHandler(grpchandler.FolderUseCases{TopLister: m.usecase}, m.validator).
				ListTopFolders(bearer(), &apiv1.ListTopFoldersRequest{TenantId: "t1", PageSize: 3})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("ListTopFolders = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestListFolderChildren(t *testing.T) {
	type callMocks struct {
		validator *validatormocks.MockValidator
		usecase   *usecasemocks.MockFolderChildrenLister
	}
	type callCase struct {
		setup   func(m callMocks)
		want    *apiv1.ListFolderChildrenResponse
		wantErr error
	}
	in := input.FolderChildrenLister{Token: "tok", TenantID: "t1", FolderID: "f1", PageSize: 3}
	tests := map[string]callCase{
		"ok": {want: &apiv1.ListFolderChildrenResponse{NextPageToken: "n"}, setup: func(m callMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().ListFolderChildren(gomock.Any(), in).Return(&output.FolderChildrenLister{NextPageToken: "n"}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().ListFolderChildren(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := callMocks{validator: validatormocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockFolderChildrenLister(ctrl)}
			tc.setup(m)

			res, err := grpchandler.NewFolderHandler(grpchandler.FolderUseCases{ChildrenLister: m.usecase}, m.validator).
				ListFolderChildren(bearer(), &apiv1.ListFolderChildrenRequest{TenantId: "t1", FolderId: "f1", PageSize: 3})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("ListFolderChildren = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestGetFolder(t *testing.T) {
	type callMocks struct {
		validator *validatormocks.MockValidator
		usecase   *usecasemocks.MockFolderViewer
	}
	type callCase struct {
		setup   func(m callMocks)
		want    *apiv1.GetFolderResponse
		wantErr error
	}
	in := input.FolderViewer{Token: "tok", TenantID: "t1", FolderID: "f1"}
	tests := map[string]callCase{
		"ok": {want: &apiv1.GetFolderResponse{Folder: sentFolder}, setup: func(m callMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().GetFolder(gomock.Any(), in).Return(&output.FolderViewer{Folder: describedFolder}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().GetFolder(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := callMocks{validator: validatormocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockFolderViewer(ctrl)}
			tc.setup(m)

			res, err := grpchandler.NewFolderHandler(grpchandler.FolderUseCases{Viewer: m.usecase}, m.validator).
				GetFolder(bearer(), &apiv1.GetFolderRequest{TenantId: "t1", FolderId: "f1"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("GetFolder = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestCreateFolder(t *testing.T) {
	type callMocks struct {
		validator *validatormocks.MockValidator
		usecase   *usecasemocks.MockFolderCreator
	}
	type callCase struct {
		setup   func(m callMocks)
		want    *apiv1.CreateFolderResponse
		wantErr error
	}
	in := input.FolderCreator{Token: "tok", TenantID: "t1", ParentID: "f0", Name: "Plans"}
	tests := map[string]callCase{
		"ok": {want: &apiv1.CreateFolderResponse{Folder: sentFolder}, setup: func(m callMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().CreateFolder(gomock.Any(), in).Return(&output.FolderCreator{Folder: describedFolder}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().CreateFolder(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := callMocks{validator: validatormocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockFolderCreator(ctrl)}
			tc.setup(m)

			res, err := grpchandler.NewFolderHandler(grpchandler.FolderUseCases{Creator: m.usecase}, m.validator).
				CreateFolder(bearer(), &apiv1.CreateFolderRequest{TenantId: "t1", ParentFolderId: "f0", Name: "Plans"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("CreateFolder = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestRenameFolder(t *testing.T) {
	type callMocks struct {
		validator *validatormocks.MockValidator
		usecase   *usecasemocks.MockFolderRenamer
	}
	type callCase struct {
		setup   func(m callMocks)
		want    *apiv1.RenameFolderResponse
		wantErr error
	}
	in := input.FolderRenamer{Token: "tok", TenantID: "t1", FolderID: "f1", Name: "Plans"}
	tests := map[string]callCase{
		"ok": {want: &apiv1.RenameFolderResponse{Folder: sentFolder}, setup: func(m callMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().RenameFolder(gomock.Any(), in).Return(&output.FolderRenamer{Folder: describedFolder}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().RenameFolder(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := callMocks{validator: validatormocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockFolderRenamer(ctrl)}
			tc.setup(m)

			res, err := grpchandler.NewFolderHandler(grpchandler.FolderUseCases{Renamer: m.usecase}, m.validator).
				RenameFolder(bearer(), &apiv1.RenameFolderRequest{TenantId: "t1", FolderId: "f1", Name: "Plans"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("RenameFolder = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestMoveFolder(t *testing.T) {
	type callMocks struct {
		validator *validatormocks.MockValidator
		usecase   *usecasemocks.MockFolderMover
	}
	type callCase struct {
		setup   func(m callMocks)
		want    *apiv1.MoveFolderResponse
		wantErr error
	}
	in := input.FolderMover{Token: "tok", TenantID: "t1", FolderID: "f1", DestinationID: "f2"}
	tests := map[string]callCase{
		"ok": {want: &apiv1.MoveFolderResponse{Folder: sentFolder}, setup: func(m callMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().MoveFolder(gomock.Any(), in).Return(&output.FolderMover{Folder: describedFolder}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().MoveFolder(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := callMocks{validator: validatormocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockFolderMover(ctrl)}
			tc.setup(m)

			res, err := grpchandler.NewFolderHandler(grpchandler.FolderUseCases{Mover: m.usecase}, m.validator).
				MoveFolder(bearer(), &apiv1.MoveFolderRequest{TenantId: "t1", FolderId: "f1", DestinationFolderId: "f2"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("MoveFolder = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestDeleteFolder(t *testing.T) {
	type callMocks struct {
		validator *validatormocks.MockValidator
		usecase   *usecasemocks.MockFolderDeleter
	}
	type callCase struct {
		setup   func(m callMocks)
		want    *apiv1.DeleteFolderResponse
		wantErr error
	}
	in := input.FolderDeleter{Token: "tok", TenantID: "t1", FolderID: "f1"}
	tests := map[string]callCase{
		"ok": {want: &apiv1.DeleteFolderResponse{}, setup: func(m callMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.usecase.EXPECT().DeleteFolder(gomock.Any(), in).Return(nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m callMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.usecase.EXPECT().DeleteFolder(gomock.Any(), in).Return(apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := callMocks{validator: validatormocks.NewMockValidator(ctrl), usecase: usecasemocks.NewMockFolderDeleter(ctrl)}
			tc.setup(m)

			res, err := grpchandler.NewFolderHandler(grpchandler.FolderUseCases{Deleter: m.usecase}, m.validator).
				DeleteFolder(bearer(), &apiv1.DeleteFolderRequest{TenantId: "t1", FolderId: "f1"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("DeleteFolder = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

// The rules declared on the inputs, as the validator the server injects reads them.
func TestFolderInputRules(t *testing.T) {
	type ruleCase struct {
		in      any
		wantErr error
	}
	const id = "00000002-0000-7000-8000-00000000000a"
	invalid := apperror.ErrInvalidInput
	tests := map[string]ruleCase{
		"top level":               {in: input.TopFolderLister{TenantID: id, PageSize: 100, PageToken: strings.Repeat("a", 4096)}},
		"top level, no tenant":    {in: input.TopFolderLister{}, wantErr: invalid},
		"top level, not an id":    {in: input.TopFolderLister{TenantID: "acme"}, wantErr: invalid},
		"top level, page 101":     {in: input.TopFolderLister{TenantID: id, PageSize: 101}, wantErr: invalid},
		"top level, page -1":      {in: input.TopFolderLister{TenantID: id, PageSize: -1}, wantErr: invalid},
		"top level, long token":   {in: input.TopFolderLister{TenantID: id, PageToken: strings.Repeat("a", 4097)}, wantErr: invalid},
		"children":                {in: input.FolderChildrenLister{TenantID: id, FolderID: id, PageSize: 100, PageToken: strings.Repeat("a", 4096)}},
		"children, no tenant":     {in: input.FolderChildrenLister{FolderID: id}, wantErr: invalid},
		"children, no folder":     {in: input.FolderChildrenLister{TenantID: id}, wantErr: invalid},
		"children, not an id":     {in: input.FolderChildrenLister{TenantID: id, FolderID: "x"}, wantErr: invalid},
		"children, page 101":      {in: input.FolderChildrenLister{TenantID: id, FolderID: id, PageSize: 101}, wantErr: invalid},
		"children, page -1":       {in: input.FolderChildrenLister{TenantID: id, FolderID: id, PageSize: -1}, wantErr: invalid},
		"children, long token":    {in: input.FolderChildrenLister{TenantID: id, FolderID: id, PageToken: strings.Repeat("a", 4097)}, wantErr: invalid},
		"a folder":                {in: input.FolderViewer{TenantID: id, FolderID: id}},
		"a folder, no tenant":     {in: input.FolderViewer{FolderID: id}, wantErr: invalid},
		"create at the top":       {in: input.FolderCreator{TenantID: id, Name: "a"}},
		"create inside, name 255": {in: input.FolderCreator{TenantID: id, ParentID: id, Name: strings.Repeat("é", 255)}},
		"create, no tenant":       {in: input.FolderCreator{Name: "a"}, wantErr: invalid},
		"create, bad parent":      {in: input.FolderCreator{TenantID: id, ParentID: "x", Name: "a"}, wantErr: invalid},
		"create, no name":         {in: input.FolderCreator{TenantID: id}, wantErr: invalid},
		"create, name 256":        {in: input.FolderCreator{TenantID: id, Name: strings.Repeat("a", 256)}, wantErr: invalid},
		"create, name NUL":        {in: input.FolderCreator{TenantID: id, Name: "a\x00"}, wantErr: invalid},
		"rename, name 255":        {in: input.FolderRenamer{TenantID: id, FolderID: id, Name: strings.Repeat("é", 255)}},
		"rename, no tenant":       {in: input.FolderRenamer{FolderID: id, Name: "a"}, wantErr: invalid},
		"rename, no folder":       {in: input.FolderRenamer{TenantID: id, Name: "a"}, wantErr: invalid},
		"rename, no name":         {in: input.FolderRenamer{TenantID: id, FolderID: id}, wantErr: invalid},
		"rename, name 256":        {in: input.FolderRenamer{TenantID: id, FolderID: id, Name: strings.Repeat("a", 256)}, wantErr: invalid},
		"rename, name NUL":        {in: input.FolderRenamer{TenantID: id, FolderID: id, Name: "a\x00"}, wantErr: invalid},
		"move to the top":         {in: input.FolderMover{TenantID: id, FolderID: id}},
		"move into a folder":      {in: input.FolderMover{TenantID: id, FolderID: id, DestinationID: id}},
		"move, no tenant":         {in: input.FolderMover{FolderID: id}, wantErr: invalid},
		"move, no folder":         {in: input.FolderMover{TenantID: id}, wantErr: invalid},
		"move, bad destination":   {in: input.FolderMover{TenantID: id, FolderID: id, DestinationID: "x"}, wantErr: invalid},
		"delete":                  {in: input.FolderDeleter{TenantID: id, FolderID: id}},
		"delete, no tenant":       {in: input.FolderDeleter{FolderID: id}, wantErr: invalid},
		"delete, not an id":       {in: input.FolderDeleter{TenantID: id, FolderID: "x"}, wantErr: invalid},
		"a folder, not an id":     {in: input.FolderViewer{TenantID: id, FolderID: "x"}, wantErr: invalid},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := helper.NewStructValidator().Validate(context.Background(), tc.in)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
