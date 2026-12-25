package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// FolderMover moves a folder with everything inside.
type FolderMover interface {
	// MoveFolder needs tenant.folder.move on the folder, and tenant.folder.create
	// on the destination, or on the tenant for the top level. Into itself or its
	// own subtree is apperror.ErrInvalidMove, below the deepest level
	// ErrTreeTooDeep.
	MoveFolder(ctx context.Context, in input.FolderMover) (*output.FolderMover, error)
}
