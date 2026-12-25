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
