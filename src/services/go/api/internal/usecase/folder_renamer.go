package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// FolderRenamer changes the name of a folder.
type FolderRenamer interface {
	// RenameFolder needs tenant.folder.edit.
	RenameFolder(ctx context.Context, in input.FolderRenamer) (*output.FolderRenamer, error)
}
