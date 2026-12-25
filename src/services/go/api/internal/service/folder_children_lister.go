package service

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// FolderChildrenListerService implements usecase.FolderChildrenLister.
type FolderChildrenListerService struct {
	authorizer usecasehelper.TenantAuthorizer
	pager      usecasehelper.ItemPager
}

var _ usecase.FolderChildrenLister = (*FolderChildrenListerService)(nil)

// NewFolderChildrenListerService builds the service.
func NewFolderChildrenListerService(authorizer usecasehelper.TenantAuthorizer, pager usecasehelper.ItemPager) *FolderChildrenListerService {
	return &FolderChildrenListerService{authorizer: authorizer, pager: pager}
}

// ListFolderChildren implements usecase.FolderChildrenLister.
func (s *FolderChildrenListerService) ListFolderChildren(ctx context.Context, in input.FolderChildrenLister) (*output.FolderChildrenLister, error) {
	folder, err := s.authorizer.AuthorizeItem(ctx, in.Token,
		model.ItemKey{TenantID: in.TenantID, ID: in.FolderID, Kind: model.ItemFolder}, model.PermissionTenantFolderView)
	if err != nil {
		return nil, err
	}
	page, err := s.pager.ListVisible(ctx, model.ListVisibleItemsParams{
		CallerID: folder.CallerID, TenantID: folder.Item.TenantID, FolderID: folder.Item.ID,
		PageSize: in.PageSize, PageToken: in.PageToken,
	})
	if err != nil {
		return nil, err
	}
	return &output.FolderChildrenLister{Items: listedItems(page.Items), NextPageToken: page.NextPageToken}, nil
}
