package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

var (
	// f1 of t1, as the caller names it and as the authorizer returns it
	folderKey   = model.ItemKey{TenantID: "t1", ID: "f1", Kind: model.ItemFolder}
	foundFolder = &model.AuthorizedItem{CallerID: "u1", Item: model.Item{ID: "f1", TenantID: "t1", Kind: model.ItemFolder, Name: "Plans"}}
	listedPage  = &model.ItemPage{NextPageToken: "n", Items: []model.Item{
		{ID: "f2", Kind: model.ItemFolder, Name: "Design", UpdatedAt: time.Unix(1, 0)},
		{ID: "d1", Kind: model.ItemDocument, Name: "a.md", ContentType: "text/markdown", SizeBytes: 5, UpdatedAt: time.Unix(2, 0)},
	}}
	listedOutput = []output.Item{
		{ID: "f2", Kind: "folder", Name: "Design", UpdatedAt: time.Unix(1, 0)},
		{ID: "d1", Kind: "document", Name: "a.md", ContentType: "text/markdown", SizeBytes: 5, UpdatedAt: time.Unix(2, 0)},
	}
)

func TestTopFolderLister(t *testing.T) {
	type listMocks struct {
		authorizer *helpermocks.MockTenantAuthorizer
		pager      *helpermocks.MockItemPager
	}
	type listCase struct {
		setup   func(m listMocks)
		want    *output.TopFolderLister
		wantErr error
	}
	params := model.ListVisibleItemsParams{CallerID: "u1", TenantID: "t1", PageSize: 3, PageToken: "p"}
	tests := map[string]listCase{
		"the caller's page of the top level": {want: &output.TopFolderLister{Items: listedOutput, NextPageToken: "n"}, setup: func(m listMocks) {
			gomock.InOrder(
				m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", model.Permission("tenant.profile.view")).Return("u1", nil),
				m.pager.EXPECT().ListVisible(gomock.Any(), params).Return(listedPage, nil),
			)
		}},
		"a refused caller lists nothing": {wantErr: apperror.ErrNotFound, setup: func(m listMocks) {
			m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", gomock.Any()).Return("", apperror.ErrNotFound)
		}},
		"the list fails": {wantErr: apperror.ErrUnavailable, setup: func(m listMocks) {
			m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", gomock.Any()).Return("u1", nil)
			m.pager.EXPECT().ListVisible(gomock.Any(), params).Return(nil, apperror.ErrUnavailable)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := listMocks{authorizer: helpermocks.NewMockTenantAuthorizer(ctrl), pager: helpermocks.NewMockItemPager(ctrl)}
			tc.setup(m)

			got, err := service.NewTopFolderListerService(m.authorizer, m.pager).ListTopFolders(context.Background(),
				input.TopFolderLister{Token: "tok", TenantID: "t1", PageSize: 3, PageToken: "p"})

			if diff := cmp.Diff(tc.want, got); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("ListTopFolders (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}

func TestFolderChildrenLister(t *testing.T) {
	type listMocks struct {
		authorizer *helpermocks.MockTenantAuthorizer
		pager      *helpermocks.MockItemPager
	}
	type listCase struct {
		setup   func(m listMocks)
		want    *output.FolderChildrenLister
		wantErr error
	}
	params := model.ListVisibleItemsParams{CallerID: "u1", TenantID: "t1", FolderID: "f1", PageSize: 3, PageToken: "p"}
	tests := map[string]listCase{
		"the caller's page of the folder": {want: &output.FolderChildrenLister{Items: listedOutput, NextPageToken: "n"}, setup: func(m listMocks) {
			gomock.InOrder(
				m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", folderKey, model.Permission("tenant.folder.view")).Return(foundFolder, nil),
				m.pager.EXPECT().ListVisible(gomock.Any(), params).Return(listedPage, nil),
			)
		}},
		"a refused caller lists nothing": {wantErr: apperror.ErrNotFound, setup: func(m listMocks) {
			m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", folderKey, gomock.Any()).Return(nil, apperror.ErrNotFound)
		}},
		"the list fails": {wantErr: apperror.ErrUnavailable, setup: func(m listMocks) {
			m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", folderKey, gomock.Any()).Return(foundFolder, nil)
			m.pager.EXPECT().ListVisible(gomock.Any(), params).Return(nil, apperror.ErrUnavailable)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := listMocks{authorizer: helpermocks.NewMockTenantAuthorizer(ctrl), pager: helpermocks.NewMockItemPager(ctrl)}
			tc.setup(m)

			got, err := service.NewFolderChildrenListerService(m.authorizer, m.pager).ListFolderChildren(context.Background(),
				input.FolderChildrenLister{Token: "tok", TenantID: "t1", FolderID: "f1", PageSize: 3, PageToken: "p"})

			if diff := cmp.Diff(tc.want, got); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("ListFolderChildren (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}

func TestFolderViewer(t *testing.T) {
	type viewMocks struct {
		authorizer *helpermocks.MockTenantAuthorizer
		describer  *helpermocks.MockFolderDescriber
	}
	type viewCase struct {
		setup   func(m viewMocks)
		want    *output.FolderViewer
		wantErr error
	}
	tests := map[string]viewCase{
		"described for the caller": {want: &output.FolderViewer{Folder: output.Folder{ID: "f1", Name: "Plans"}}, setup: func(m viewMocks) {
			gomock.InOrder(
				m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", folderKey, model.Permission("tenant.folder.view")).Return(foundFolder, nil),
				m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", foundFolder.Item).Return(&output.Folder{ID: "f1", Name: "Plans"}, nil),
			)
		}},
		"a refused caller is told nothing": {wantErr: apperror.ErrNotFound, setup: func(m viewMocks) {
			m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", folderKey, gomock.Any()).Return(nil, apperror.ErrNotFound)
		}},
		"it cannot be described": {wantErr: apperror.ErrUnavailable, setup: func(m viewMocks) {
			m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", folderKey, gomock.Any()).Return(foundFolder, nil)
			m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", foundFolder.Item).Return(nil, apperror.ErrUnavailable)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := viewMocks{authorizer: helpermocks.NewMockTenantAuthorizer(ctrl), describer: helpermocks.NewMockFolderDescriber(ctrl)}
			tc.setup(m)

			got, err := service.NewFolderViewerService(m.authorizer, m.describer).GetFolder(context.Background(),
				input.FolderViewer{Token: "tok", TenantID: "t1", FolderID: "f1"})

			if diff := cmp.Diff(tc.want, got); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("GetFolder (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}
