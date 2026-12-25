package service

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// FolderViewerService implements usecase.FolderViewer.
type FolderViewerService struct {
	authorizer usecasehelper.TenantAuthorizer
	describer  usecasehelper.FolderDescriber
}

var _ usecase.FolderViewer = (*FolderViewerService)(nil)

// NewFolderViewerService builds the service.
func NewFolderViewerService(authorizer usecasehelper.TenantAuthorizer, describer usecasehelper.FolderDescriber) *FolderViewerService {
	return &FolderViewerService{authorizer: authorizer, describer: describer}
}

// GetFolder implements usecase.FolderViewer.
func (s *FolderViewerService) GetFolder(ctx context.Context, in input.FolderViewer) (*output.FolderViewer, error) {
	found, err := s.authorizer.AuthorizeItem(ctx, in.Token,
		model.ItemKey{TenantID: in.TenantID, ID: in.FolderID, Kind: model.ItemFolder}, model.PermissionTenantFolderView)
	if err != nil {
		return nil, err
	}
	folder, err := s.describer.DescribeFolder(ctx, found.CallerID, found.Item)
	if err != nil {
		return nil, err
	}
	return &output.FolderViewer{Folder: *folder}, nil
}
