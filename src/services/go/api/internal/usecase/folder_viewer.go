package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// FolderViewer shows one folder.
type FolderViewer interface {
	// GetFolder needs tenant.folder.view.
	GetFolder(ctx context.Context, in input.FolderViewer) (*output.FolderViewer, error)
}
