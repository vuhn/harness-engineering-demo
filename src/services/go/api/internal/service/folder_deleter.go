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
)

// FolderDeleterService implements usecase.FolderDeleter.
type FolderDeleterService struct {
	authorizer usecasehelper.TenantAuthorizer
	guard      usecasehelper.AccessWriteGuard
	activities gateway.ActivityRecorder
}

var _ usecase.FolderDeleter = (*FolderDeleterService)(nil)

// NewFolderDeleterService builds the service.
func NewFolderDeleterService(authorizer usecasehelper.TenantAuthorizer, guard usecasehelper.AccessWriteGuard,
	activities gateway.ActivityRecorder) *FolderDeleterService {
	return &FolderDeleterService{authorizer: authorizer, guard: guard, activities: activities}
}

// DeleteFolder implements usecase.FolderDeleter. No tuple is removed: the
// authorizer finds no deleted item, so it never asks about one.
func (s *FolderDeleterService) DeleteFolder(ctx context.Context, in input.FolderDeleter) error {
	found, err := s.authorizer.AuthorizeItem(ctx, in.Token, folderIn(in.TenantID, in.FolderID), model.PermissionTenantFolderDelete)
	if err != nil {
		return err
	}
	err = s.guard.Write(ctx, treeLocks(in.TenantID), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if err := requireLive(ctx, repos.Items, in.TenantID, in.FolderID); err != nil {
			return nil, err
		}
		if err := repos.Items.DeleteItem(ctx, in.TenantID, in.FolderID); err != nil {
			return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("delete folder: %w", err))
		}
		return nil, nil
	})
	if err != nil {
		return err
	}
	s.activities.Record(ctx, model.Activity{ActorID: found.CallerID, Action: model.ActionFolderDelete,
		TargetID: in.FolderID, TenantID: in.TenantID})
	return nil
}
