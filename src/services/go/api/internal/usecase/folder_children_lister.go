package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// FolderChildrenLister lists what is directly inside a folder.
type FolderChildrenLister interface {
	// ListFolderChildren needs tenant.folder.view, and leaves out items without their own view key.
	ListFolderChildren(ctx context.Context, in input.FolderChildrenLister) (*output.FolderChildrenLister, error)
}
