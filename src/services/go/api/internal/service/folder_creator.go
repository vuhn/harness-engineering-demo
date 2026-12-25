package service

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// FolderCreatorService implements usecase.FolderCreator.
type FolderCreatorService struct {
	authorizer usecasehelper.TenantAuthorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
	describer  usecasehelper.FolderDescriber
}

var _ usecase.FolderCreator = (*FolderCreatorService)(nil)

// NewFolderCreatorService builds the service.
func NewFolderCreatorService(authorizer usecasehelper.TenantAuthorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder, describer usecasehelper.FolderDescriber) *FolderCreatorService {
	return &FolderCreatorService{authorizer: authorizer, guard: guard, activities: activities, describer: describer}
}

// CreateFolder implements usecase.FolderCreator.
func (s *FolderCreatorService) CreateFolder(ctx context.Context, in input.FolderCreator) (*output.FolderCreator, error) {
	callerID, err := s.authorize(ctx, in)
	if err != nil {
		return nil, err
	}
	var folder *model.Item
	err = s.guard.Write(ctx, treeLocks(in.TenantID), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if err := requireRoomIn(ctx, repos.Items, in.TenantID, in.ParentID); err != nil {
			return nil, err
		}
		folder, err = repos.Items.CreateFolder(ctx, model.CreateFolderParams{
			TenantID: in.TenantID, ParentID: in.ParentID, Name: in.Name, OwnerID: callerID,
		})
		if err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("create folder: %w", err))
		}
		return &model.AccessChange{Writes: helper.ItemTuples(model.ItemAccess{
			TenantID: in.TenantID, ID: folder.ID, Kind: model.ItemFolder, ParentID: in.ParentID, OwnerID: callerID,
		})}, nil
	})
	if err != nil {
		return nil, err
	}
	s.activities.Record(ctx, model.Activity{ActorID: callerID, Action: model.ActionFolderCreate,
		TargetID: folder.ID, TenantID: in.TenantID})
	described, err := s.describer.DescribeFolder(ctx, callerID, *folder)
	if err != nil {
		return nil, err
	}
	return &output.FolderCreator{Folder: *described}, nil
}

// authorize returns the caller who may create there.
func (s *FolderCreatorService) authorize(ctx context.Context, in input.FolderCreator) (string, error) {
	if in.ParentID == "" {
		return s.authorizer.AuthorizeTenant(ctx, in.Token, in.TenantID, model.PermissionTenantFolderCreate)
	}
	parent, err := s.authorizer.AuthorizeItem(ctx, in.Token, folderIn(in.TenantID, in.ParentID), model.PermissionTenantFolderCreate)
	if err != nil {
		return "", err
	}
	return parent.CallerID, nil
}

// requireRoomIn refuses a parent that was deleted meanwhile, or one that is at
// the deepest level already. The top level always has room.
func requireRoomIn(ctx context.Context, items gateway.ItemStore, tenantID, parentID string) error {
	if parentID == "" {
		return nil
	}
	parent, err := items.FindItem(ctx, folderIn(tenantID, parentID))
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("find parent folder: %w", err))
	}
	if parent == nil {
		return apperror.ErrNotFound
	}
	place, err := items.FindPlace(ctx, tenantID, parentID)
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("find place of parent folder: %w", err))
	}
	if place.Level+1 > model.MaxItemLevel {
		return apperror.ErrTreeTooDeep
	}
	return nil
}
