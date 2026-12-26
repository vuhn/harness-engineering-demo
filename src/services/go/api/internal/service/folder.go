package service

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// folderIn names a folder the caller asked for.
func folderIn(tenantID, folderID string) model.ItemKey {
	return model.ItemKey{TenantID: tenantID, ID: folderID, Kind: model.ItemFolder}
}

// treeLocks make the changes of one tenant's tree wait for each other. What a
// change depends on is read again under them.
func treeLocks(tenantID string) model.Locks {
	return model.Locks{Access: model.AccessLockShared, TenantID: tenantID}
}

// authorizePlace returns the caller who may put something into the folder, or at
// the top level for an empty ID.
func authorizePlace(ctx context.Context, authorizer usecasehelper.TenantAuthorizer, token, tenantID, folderID string) (string, error) {
	if folderID == "" {
		return authorizer.AuthorizeTenant(ctx, token, tenantID, model.PermissionTenantFolderCreate)
	}
	folder, err := authorizer.AuthorizeItem(ctx, token, folderIn(tenantID, folderID), model.PermissionTenantFolderCreate)
	if err != nil {
		return "", err
	}
	return folder.CallerID, nil
}

// requireLive refuses a folder that was deleted meanwhile. The top level, an
// empty ID, is always there.
func requireLive(ctx context.Context, items gateway.ItemStore, tenantID, folderID string) error {
	if folderID == "" {
		return nil
	}
	folder, err := items.FindItem(ctx, folderIn(tenantID, folderID))
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("find folder: %w", err))
	}
	if folder == nil {
		return apperror.ErrNotFound
	}
	return nil
}

// requireRoom refuses to put something with that many levels below it into a
// folder that is too deep for it. The top level, an empty ID, has room for whatever
// fits in the tree.
func requireRoom(ctx context.Context, items gateway.ItemStore, tenantID, folderID string, height int) error {
	if folderID == "" {
		return nil
	}
	place, err := items.FindPlace(ctx, tenantID, folderID)
	if err != nil {
		return apperror.ErrUnavailable.WithCause(fmt.Errorf("find place of folder: %w", err))
	}
	if place.Level+1+height > model.MaxItemLevel {
		return apperror.ErrTreeTooDeep
	}
	return nil
}

func listedItems(items []model.Item) []output.Item {
	var listed []output.Item
	for _, i := range items {
		listed = append(listed, output.Item{ID: i.ID, Kind: string(i.Kind), Name: i.Name,
			ContentType: i.ContentType, SizeBytes: i.SizeBytes, UpdatedAt: i.UpdatedAt})
	}
	return listed
}
