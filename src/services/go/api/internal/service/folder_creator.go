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
	callerID, err := authorizePlace(ctx, s.authorizer, in.Token, in.TenantID, in.ParentID)
	if err != nil {
		return nil, err
	}
	var folder *model.Item
	err = s.guard.Write(ctx, treeLocks(in.TenantID), func(ctx context.Context, repos gateway.Repositories) (*model.AccessChange, error) {
		if err := requireLive(ctx, repos.Items, in.TenantID, in.ParentID); err != nil {
			return nil, err
		}
		if err := requireRoom(ctx, repos.Items, in.TenantID, in.ParentID, 0); err != nil {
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
