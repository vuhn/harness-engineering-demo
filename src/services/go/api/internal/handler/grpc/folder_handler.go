package grpchandler

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// FolderUseCases are the operations FolderHandler serves.
type FolderUseCases struct {
	TopLister      usecase.TopFolderLister
	ChildrenLister usecase.FolderChildrenLister
	Viewer         usecase.FolderViewer
	Creator        usecase.FolderCreator
	Renamer        usecase.FolderRenamer
	Mover          usecase.FolderMover
	Deleter        usecase.FolderDeleter
}

// FolderHandler serves apiv1.FolderService.
type FolderHandler struct {
	apiv1.UnimplementedFolderServiceServer
	usecases  FolderUseCases
	validator helper.Validator
}

// NewFolderHandler builds the handler.
func NewFolderHandler(usecases FolderUseCases, validator helper.Validator) *FolderHandler {
	return &FolderHandler{usecases: usecases, validator: validator}
}

// ListTopFolders implements apiv1.FolderServiceServer.
func (h *FolderHandler) ListTopFolders(ctx context.Context, req *apiv1.ListTopFoldersRequest) (*apiv1.ListTopFoldersResponse, error) {
	in := mapper.ToTopFolderListerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.TopLister.ListTopFolders(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToListTopFoldersResponse(out), nil
}

// GetFolder implements apiv1.FolderServiceServer.
func (h *FolderHandler) GetFolder(ctx context.Context, req *apiv1.GetFolderRequest) (*apiv1.GetFolderResponse, error) {
	in := mapper.ToFolderViewerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Viewer.GetFolder(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToGetFolderResponse(out), nil
}

// ListFolderChildren implements apiv1.FolderServiceServer.
func (h *FolderHandler) ListFolderChildren(ctx context.Context, req *apiv1.ListFolderChildrenRequest) (*apiv1.ListFolderChildrenResponse, error) {
	in := mapper.ToFolderChildrenListerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.ChildrenLister.ListFolderChildren(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToListFolderChildrenResponse(out), nil
}

// CreateFolder implements apiv1.FolderServiceServer.
func (h *FolderHandler) CreateFolder(ctx context.Context, req *apiv1.CreateFolderRequest) (*apiv1.CreateFolderResponse, error) {
	in := mapper.ToFolderCreatorInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Creator.CreateFolder(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToCreateFolderResponse(out), nil
}

// RenameFolder implements apiv1.FolderServiceServer.
func (h *FolderHandler) RenameFolder(ctx context.Context, req *apiv1.RenameFolderRequest) (*apiv1.RenameFolderResponse, error) {
	in := mapper.ToFolderRenamerInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Renamer.RenameFolder(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToRenameFolderResponse(out), nil
}

// MoveFolder implements apiv1.FolderServiceServer.
func (h *FolderHandler) MoveFolder(ctx context.Context, req *apiv1.MoveFolderRequest) (*apiv1.MoveFolderResponse, error) {
	in := mapper.ToFolderMoverInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	out, err := h.usecases.Mover.MoveFolder(ctx, in)
	if err != nil {
		return nil, err
	}
	return mapper.ToMoveFolderResponse(out), nil
}

// DeleteFolder implements apiv1.FolderServiceServer.
func (h *FolderHandler) DeleteFolder(ctx context.Context, req *apiv1.DeleteFolderRequest) (*apiv1.DeleteFolderResponse, error) {
	in := mapper.ToFolderDeleterInput(helper.BearerToken(ctx), req)
	if err := h.validator.Validate(ctx, in); err != nil {
		return nil, err
	}
	if err := h.usecases.Deleter.DeleteFolder(ctx, in); err != nil {
		return nil, err
	}
	return &apiv1.DeleteFolderResponse{}, nil
}
