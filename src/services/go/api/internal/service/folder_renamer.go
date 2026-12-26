package service

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// FolderRenamerService implements usecase.FolderRenamer.
type FolderRenamerService struct {
	authorizer usecasehelper.TenantAuthorizer
	items      gateway.ItemRepository
	activities gateway.ActivityRecorder
	describer  usecasehelper.FolderDescriber
}

var _ usecase.FolderRenamer = (*FolderRenamerService)(nil)

// NewFolderRenamerService builds the service.
func NewFolderRenamerService(authorizer usecasehelper.TenantAuthorizer, items gateway.ItemRepository,
	activities gateway.ActivityRecorder, describer usecasehelper.FolderDescriber) *FolderRenamerService {
	return &FolderRenamerService{authorizer: authorizer, items: items, activities: activities, describer: describer}
}

// RenameFolder implements usecase.FolderRenamer. A name grants no access and
// changes no tree, so it takes no lock and writes no tuple.
func (s *FolderRenamerService) RenameFolder(ctx context.Context, in input.FolderRenamer) (*output.FolderRenamer, error) {
	found, err := s.authorizer.AuthorizeItem(ctx, in.Token, folderIn(in.TenantID, in.FolderID), model.PermissionTenantFolderEdit)
	if err != nil {
		return nil, err
	}
	folder, err := s.items.RenameItem(ctx, folderIn(in.TenantID, in.FolderID), in.Name)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("rename folder: %w", err))
	}
	if folder == nil {
		return nil, apperror.ErrNotFound
	}
	s.activities.Record(ctx, model.Activity{ActorID: found.CallerID, Action: model.ActionFolderEdit,
		TargetID: folder.ID, TenantID: folder.TenantID})
	described, err := s.describer.DescribeFolder(ctx, found.CallerID, *folder)
	if err != nil {
		return nil, err
	}
	return &output.FolderRenamer{Folder: *described}, nil
}
