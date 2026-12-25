package usecase

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// TopFolderLister lists the top-level folders of a tenant that the caller may view.
type TopFolderLister interface {
	// ListTopFolders needs tenant.profile.view, and leaves out folders without tenant.folder.view.
	ListTopFolders(ctx context.Context, in input.TopFolderLister) (*output.TopFolderLister, error)
}
