package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
)

// FolderDeleter deletes a folder with everything inside. It cannot be restored.
type FolderDeleter interface {
	// DeleteFolder needs tenant.folder.delete.
	DeleteFolder(ctx context.Context, in input.FolderDeleter) error
}
