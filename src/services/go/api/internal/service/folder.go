package service

import (
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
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

func listedItems(items []model.Item) []output.Item {
	var listed []output.Item
	for _, i := range items {
		listed = append(listed, output.Item{ID: i.ID, Kind: string(i.Kind), Name: i.Name,
			ContentType: i.ContentType, SizeBytes: i.SizeBytes, UpdatedAt: i.UpdatedAt})
	}
	return listed
}
