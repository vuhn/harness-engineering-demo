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

// FolderMoverService implements usecase.FolderMover.
type FolderMoverService struct {
	authorizer usecasehelper.TenantAuthorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
	describer  usecasehelper.FolderDescriber
}

var _ usecase.FolderMover = (*FolderMoverService)(nil)

// NewFolderMoverService builds the service.
func NewFolderMoverService(authorizer usecasehelper.TenantAuthorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder, describer usecasehelper.FolderDescriber) *FolderMoverService {
	return &FolderMoverService{authorizer: authorizer, guard: guard, activities: activities, describer: describer}
}

// MoveFolder implements usecase.FolderMover. Both ends have one owner, so a move
// changes nobody's access.
func (s *FolderMoverService) MoveFolder(ctx context.Context, in input.FolderMover) (*output.FolderMover, error) {
	found, err := s.authorizer.AuthorizeItem(ctx, in.Token, folderIn(in.TenantID, in.FolderID), model.PermissionTenantFolderMove)
	if err != nil {
		return nil, err
	}
	if _, err := authorizePlace(ctx, s.authorizer, in.Token, in.TenantID, in.DestinationID); err != nil {
		return nil, err
	}
	folder, moved := &found.Item, false
	err = s.guard.Write(ctx, treeLocks(in.TenantID), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		oldParentID, err := s.movable(ctx, repos.Items, in)
		if err != nil {
			return nil, err
		}
		if oldParentID == in.DestinationID {
			return nil, nil // it is there already
		}
		folder, err = repos.Items.MoveItem(ctx, model.MoveItemParams{
			TenantID: in.TenantID, ItemID: in.FolderID, DestinationID: in.DestinationID,
		})
		if err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("move folder: %w", err))
		}
		if folder == nil {
			return nil, apperror.ErrNotFound
		}
		moved = true
		return s.newParent(in.FolderID, oldParentID, in.DestinationID), nil
	})
	if err != nil {
		return nil, err
	}
	if moved {
		s.activities.Record(ctx, model.Activity{ActorID: found.CallerID, Action: model.ActionFolderMove,
			TargetID: in.FolderID, TenantID: in.TenantID})
	}
	described, err := s.describer.DescribeFolder(ctx, found.CallerID, *folder)
	if err != nil {
		return nil, err
	}
	return &output.FolderMover{Folder: *described}, nil
}

// movable returns the folder's parent when it may go to the destination, as the
// tree is under the lock.
func (s *FolderMoverService) movable(ctx context.Context, items gateway.ItemStore, in input.FolderMover) (string, error) {
	if err := requireLive(ctx, items, in.TenantID, in.FolderID); err != nil {
		return "", err
	}
	if err := requireLive(ctx, items, in.TenantID, in.DestinationID); err != nil {
		return "", err
	}
	place, err := items.FindPlace(ctx, in.TenantID, in.FolderID)
	if err != nil {
		return "", apperror.ErrUnavailable.WithCause(fmt.Errorf("find place of folder: %w", err))
	}
	if in.DestinationID == "" {
		return place.ParentID, nil
	}
	inside, err := items.IsInside(ctx, in.TenantID, in.DestinationID, in.FolderID)
	if err != nil {
		return "", apperror.ErrUnavailable.WithCause(fmt.Errorf("find destination in folder: %w", err))
	}
	if inside {
		return "", apperror.ErrInvalidMove
	}
	if err := requireRoom(ctx, items, in.TenantID, in.DestinationID, place.Height); err != nil {
		return "", err
	}
	return place.ParentID, nil
}

// newParent replaces the link to the folder it was in. The top level is no
// object, so it has no link.
func (s *FolderMoverService) newParent(folderID, oldParentID, parentID string) *model.AccessChange {
	folder := helper.ItemObject(model.ItemFolder, folderID)
	var change model.AccessChange
	if parentID != "" {
		change.Writes = append(change.Writes, helper.ParentTuple(folder, parentID))
	}
	if oldParentID != "" {
		change.Deletes = append(change.Deletes, helper.ParentTuple(folder, oldParentID))
	}
	return &change
}
