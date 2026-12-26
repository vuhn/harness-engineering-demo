package mapper_test

import (
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/mapper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

func TestToTopFolderListerInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *apiv1.ListTopFoldersRequest
		want  input.TopFolderLister
	}
	tests := map[string]inputCase{
		"every field": {token: "t", req: &apiv1.ListTopFoldersRequest{TenantId: "AB", PageSize: 7, PageToken: "Pp"},
			want: input.TopFolderLister{Token: "t", TenantID: "ab", PageSize: 7, PageToken: "Pp"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToTopFolderListerInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToFolderChildrenListerInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *apiv1.ListFolderChildrenRequest
		want  input.FolderChildrenLister
	}
	tests := map[string]inputCase{
		"every field": {token: "t", req: &apiv1.ListFolderChildrenRequest{TenantId: "AB", FolderId: "CD", PageSize: 7, PageToken: "Pp"},
			want: input.FolderChildrenLister{Token: "t", TenantID: "ab", FolderID: "cd", PageSize: 7, PageToken: "Pp"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToFolderChildrenListerInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToFolderViewerInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *apiv1.GetFolderRequest
		want  input.FolderViewer
	}
	tests := map[string]inputCase{
		"every field": {token: "t", req: &apiv1.GetFolderRequest{TenantId: "AB", FolderId: "CD"},
			want: input.FolderViewer{Token: "t", TenantID: "ab", FolderID: "cd"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToFolderViewerInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

var (
	outputItems = []output.Item{{ID: "d1", Kind: "document", Name: "a.md", ContentType: "text/markdown", SizeBytes: 20 << 20, UpdatedAt: time.Unix(2, 0)}}
	protoItems  = []*apiv1.Item{{Id: "d1", Kind: "document", Name: "a.md", ContentType: "text/markdown", SizeBytes: 20 << 20,
		UpdatedAt: timestamppb.New(time.Unix(2, 0))}}
	outputFolder = output.Folder{ID: "f1", Name: "Plans", OwnerID: "u1", OwnerName: "Bob", CreatedAt: time.Unix(1, 0), UpdatedAt: time.Unix(2, 0),
		Ancestors: []output.ItemAncestor{{ID: "f0", Name: "Top"}}, AllowedActions: []string{"create", "edit"}}
	protoFolder = &apiv1.Folder{Id: "f1", Name: "Plans", Owner: &apiv1.UserRef{UserId: "u1", DisplayName: "Bob"},
		CreatedAt: timestamppb.New(time.Unix(1, 0)), UpdatedAt: timestamppb.New(time.Unix(2, 0)),
		Ancestors: []*apiv1.ItemAncestor{{Id: "f0", Name: "Top"}}, AllowedActions: []string{"create", "edit"}}
)

func TestToListTopFoldersResponse(t *testing.T) {
	type responseCase struct {
		out  *output.TopFolderLister
		want *apiv1.ListTopFoldersResponse
	}
	tests := map[string]responseCase{
		"every field": {out: &output.TopFolderLister{Items: outputItems, NextPageToken: "n"},
			want: &apiv1.ListTopFoldersResponse{Items: protoItems, NextPageToken: "n"}},
		"empty": {out: &output.TopFolderLister{}, want: &apiv1.ListTopFoldersResponse{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToListTopFoldersResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToListFolderChildrenResponse(t *testing.T) {
	type responseCase struct {
		out  *output.FolderChildrenLister
		want *apiv1.ListFolderChildrenResponse
	}
	tests := map[string]responseCase{
		"every field": {out: &output.FolderChildrenLister{Items: outputItems, NextPageToken: "n"},
			want: &apiv1.ListFolderChildrenResponse{Items: protoItems, NextPageToken: "n"}},
		"empty": {out: &output.FolderChildrenLister{}, want: &apiv1.ListFolderChildrenResponse{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToListFolderChildrenResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToGetFolderResponse(t *testing.T) {
	type responseCase struct {
		out  *output.FolderViewer
		want *apiv1.GetFolderResponse
	}
	tests := map[string]responseCase{
		"every field": {out: &output.FolderViewer{Folder: outputFolder}, want: &apiv1.GetFolderResponse{Folder: protoFolder}},
		"nothing above, nothing allowed": {out: &output.FolderViewer{Folder: output.Folder{ID: "f1"}},
			want: &apiv1.GetFolderResponse{Folder: &apiv1.Folder{Id: "f1", Owner: &apiv1.UserRef{},
				CreatedAt: timestamppb.New(time.Time{}), UpdatedAt: timestamppb.New(time.Time{})}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToGetFolderResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToFolderCreatorInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *apiv1.CreateFolderRequest
		want  input.FolderCreator
	}
	tests := map[string]inputCase{
		"every field": {token: "t", req: &apiv1.CreateFolderRequest{TenantId: "AB", ParentFolderId: "CD", Name: "New Name"},
			want: input.FolderCreator{Token: "t", TenantID: "ab", ParentID: "cd", Name: "New Name"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToFolderCreatorInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToFolderRenamerInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *apiv1.RenameFolderRequest
		want  input.FolderRenamer
	}
	tests := map[string]inputCase{
		"every field": {token: "t", req: &apiv1.RenameFolderRequest{TenantId: "AB", FolderId: "CD", Name: "New Name"},
			want: input.FolderRenamer{Token: "t", TenantID: "ab", FolderID: "cd", Name: "New Name"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToFolderRenamerInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToCreateFolderResponse(t *testing.T) {
	type responseCase struct {
		out  *output.FolderCreator
		want *apiv1.CreateFolderResponse
	}
	tests := map[string]responseCase{
		"every field": {out: &output.FolderCreator{Folder: outputFolder}, want: &apiv1.CreateFolderResponse{Folder: protoFolder}},
		"nothing above, nothing allowed": {out: &output.FolderCreator{Folder: output.Folder{ID: "f1"}},
			want: &apiv1.CreateFolderResponse{Folder: &apiv1.Folder{Id: "f1", Owner: &apiv1.UserRef{},
				CreatedAt: timestamppb.New(time.Time{}), UpdatedAt: timestamppb.New(time.Time{})}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToCreateFolderResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToRenameFolderResponse(t *testing.T) {
	type responseCase struct {
		out  *output.FolderRenamer
		want *apiv1.RenameFolderResponse
	}
	tests := map[string]responseCase{
		"every field": {out: &output.FolderRenamer{Folder: outputFolder}, want: &apiv1.RenameFolderResponse{Folder: protoFolder}},
		"nothing above, nothing allowed": {out: &output.FolderRenamer{Folder: output.Folder{ID: "f1"}},
			want: &apiv1.RenameFolderResponse{Folder: &apiv1.Folder{Id: "f1", Owner: &apiv1.UserRef{},
				CreatedAt: timestamppb.New(time.Time{}), UpdatedAt: timestamppb.New(time.Time{})}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToRenameFolderResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestToFolderMoverInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *apiv1.MoveFolderRequest
		want  input.FolderMover
	}
	tests := map[string]inputCase{
		"every field": {token: "t", req: &apiv1.MoveFolderRequest{TenantId: "AB", FolderId: "CD", DestinationFolderId: "EF"},
			want: input.FolderMover{Token: "t", TenantID: "ab", FolderID: "cd", DestinationID: "ef"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToFolderMoverInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToFolderDeleterInput(t *testing.T) {
	type inputCase struct {
		token string
		req   *apiv1.DeleteFolderRequest
		want  input.FolderDeleter
	}
	tests := map[string]inputCase{
		"every field": {token: "t", req: &apiv1.DeleteFolderRequest{TenantId: "AB", FolderId: "CD"},
			want: input.FolderDeleter{Token: "t", TenantID: "ab", FolderID: "cd"}},
		"nil request": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToFolderDeleterInput(tc.token, tc.req); got != tc.want {
				t.Errorf("input = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestToMoveFolderResponse(t *testing.T) {
	type responseCase struct {
		out  *output.FolderMover
		want *apiv1.MoveFolderResponse
	}
	tests := map[string]responseCase{
		"every field": {out: &output.FolderMover{Folder: outputFolder}, want: &apiv1.MoveFolderResponse{Folder: protoFolder}},
		"nothing above, nothing allowed": {out: &output.FolderMover{Folder: output.Folder{ID: "f1"}},
			want: &apiv1.MoveFolderResponse{Folder: &apiv1.Folder{Id: "f1", Owner: &apiv1.UserRef{},
				CreatedAt: timestamppb.New(time.Time{}), UpdatedAt: timestamppb.New(time.Time{})}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := mapper.ToMoveFolderResponse(tc.out); !proto.Equal(got, tc.want) {
				t.Errorf("response = %v, want %v", got, tc.want)
			}
		})
	}
}
