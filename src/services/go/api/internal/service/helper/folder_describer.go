package helper

import (
	"context"
	"fmt"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// folderActions are the keys behind the actions a folder offers.
var folderActions = []struct {
	name       string
	permission model.Permission
}{
	{"create", model.PermissionTenantFolderCreate},
	{"edit", model.PermissionTenantFolderEdit},
	{"move", model.PermissionTenantFolderMove},
	{"delete", model.PermissionTenantFolderDelete},
}

// CheckedFolderDescriber implements usecase/helper.FolderDescriber with one
// batch of checks.
type CheckedFolderDescriber struct {
	items  gateway.ItemRepository
	access gateway.AccessChecker
}

var _ usecasehelper.FolderDescriber = (*CheckedFolderDescriber)(nil)

// NewCheckedFolderDescriber builds the describer.
func NewCheckedFolderDescriber(items gateway.ItemRepository, access gateway.AccessChecker) *CheckedFolderDescriber {
	return &CheckedFolderDescriber{items: items, access: access}
}

// DescribeFolder implements usecase/helper.FolderDescriber.
func (d *CheckedFolderDescriber) DescribeFolder(ctx context.Context, callerID string, folder model.Item) (*output.Folder, error) {
	ancestors, err := d.items.ListAncestors(ctx, folder.TenantID, folder.ID)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("describe folder: list ancestors: %w", err))
	}
	object := ItemObject(folder.Kind, folder.ID)
	checks := make([]model.AccessCheck, 0, len(folderActions)+len(ancestors))
	for _, action := range folderActions {
		checks = append(checks, model.AccessCheck{Permission: action.permission, Object: object})
	}
	for _, a := range ancestors {
		checks = append(checks, model.AccessCheck{Permission: ItemViewPermission(a.Kind), Object: ItemObject(a.Kind, a.ID)})
	}
	allowed, err := d.access.BatchCheck(ctx, callerID, checks)
	if err != nil {
		return nil, apperror.ErrUnavailable.WithCause(fmt.Errorf("describe folder: check access: %w", err))
	}
	out := &output.Folder{
		ID: folder.ID, Name: folder.Name, OwnerID: folder.OwnerID, OwnerName: folder.OwnerName,
		CreatedAt: folder.CreatedAt, UpdatedAt: folder.UpdatedAt,
	}
	for n, action := range folderActions {
		if allowed[n] {
			out.AllowedActions = append(out.AllowedActions, action.name)
		}
	}
	for n, a := range ancestors {
		if allowed[len(folderActions)+n] {
			out.Ancestors = append(out.Ancestors, output.ItemAncestor{ID: a.ID, Name: a.Name})
		}
	}
	return out, nil
}
