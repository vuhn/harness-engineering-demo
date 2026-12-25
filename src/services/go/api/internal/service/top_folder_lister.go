package service

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase"
	usecasehelper "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// TopFolderListerService implements usecase.TopFolderLister.
type TopFolderListerService struct {
	authorizer usecasehelper.TenantAuthorizer
	pager      usecasehelper.ItemPager
}

var _ usecase.TopFolderLister = (*TopFolderListerService)(nil)

// NewTopFolderListerService builds the service.
func NewTopFolderListerService(authorizer usecasehelper.TenantAuthorizer, pager usecasehelper.ItemPager) *TopFolderListerService {
	return &TopFolderListerService{authorizer: authorizer, pager: pager}
}

// ListTopFolders implements usecase.TopFolderLister.
func (s *TopFolderListerService) ListTopFolders(ctx context.Context, in input.TopFolderLister) (*output.TopFolderLister, error) {
	callerID, err := s.authorizer.AuthorizeTenant(ctx, in.Token, in.TenantID, model.PermissionTenantProfileView)
	if err != nil {
		return nil, err
	}
	page, err := s.pager.ListVisible(ctx, model.ListVisibleItemsParams{
		CallerID: callerID, TenantID: in.TenantID, PageSize: in.PageSize, PageToken: in.PageToken,
	})
	if err != nil {
		return nil, err
	}
	return &output.TopFolderLister{Items: listedItems(page.Items), NextPageToken: page.NextPageToken}, nil
}

func listedItems(items []model.Item) []output.Item {
	var listed []output.Item
	for _, i := range items {
		listed = append(listed, output.Item{ID: i.ID, Kind: string(i.Kind), Name: i.Name,
			ContentType: i.ContentType, SizeBytes: i.SizeBytes, UpdatedAt: i.UpdatedAt})
	}
	return listed
}
