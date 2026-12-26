package helper

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// FolderDescriber turns a folder into what the caller sees of it. The operation
// has authorized the caller for the folder.
type FolderDescriber interface {
	// DescribeFolder adds the folders above that the caller may view and what they
	// may do with this one. It returns apperror.ErrUnavailable when that could not
	// be found out.
	DescribeFolder(ctx context.Context, callerID string, folder model.Item) (*output.Folder, error)
}
