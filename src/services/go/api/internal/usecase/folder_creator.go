package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// FolderCreator creates a folder that the caller owns.
type FolderCreator interface {
	// CreateFolder needs tenant.folder.create on the folder it goes into, or on the
	// tenant for the top level. Below the deepest level it is
	// apperror.ErrTreeTooDeep.
	CreateFolder(ctx context.Context, in input.FolderCreator) (*output.FolderCreator, error)
}
