package mapper

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

// ToTopFolderListerInput maps the request and the caller's token to the usecase input.
func ToTopFolderListerInput(token string, req *apiv1.ListTopFoldersRequest) input.TopFolderLister {
	return input.TopFolderLister{Token: token, TenantID: canonicalID(req.GetTenantId()),
		PageSize: int(req.GetPageSize()), PageToken: req.GetPageToken()}
}

// ToListTopFoldersResponse maps the usecase output to the response.
func ToListTopFoldersResponse(out *output.TopFolderLister) *apiv1.ListTopFoldersResponse {
	return &apiv1.ListTopFoldersResponse{Items: toItems(out.Items), NextPageToken: out.NextPageToken}
}

// ToFolderChildrenListerInput maps the request and the caller's token to the usecase input.
func ToFolderChildrenListerInput(token string, req *apiv1.ListFolderChildrenRequest) input.FolderChildrenLister {
	return input.FolderChildrenLister{Token: token, TenantID: canonicalID(req.GetTenantId()), FolderID: canonicalID(req.GetFolderId()),
		PageSize: int(req.GetPageSize()), PageToken: req.GetPageToken()}
}

// ToListFolderChildrenResponse maps the usecase output to the response.
func ToListFolderChildrenResponse(out *output.FolderChildrenLister) *apiv1.ListFolderChildrenResponse {
	return &apiv1.ListFolderChildrenResponse{Items: toItems(out.Items), NextPageToken: out.NextPageToken}
}

// ToFolderViewerInput maps the request and the caller's token to the usecase input.
func ToFolderViewerInput(token string, req *apiv1.GetFolderRequest) input.FolderViewer {
	return input.FolderViewer{Token: token, TenantID: canonicalID(req.GetTenantId()), FolderID: canonicalID(req.GetFolderId())}
}

// ToGetFolderResponse maps the usecase output to the response.
func ToGetFolderResponse(out *output.FolderViewer) *apiv1.GetFolderResponse {
	return &apiv1.GetFolderResponse{Folder: toFolder(out.Folder)}
}

// ToFolderCreatorInput maps the request and the caller's token to the usecase input.
func ToFolderCreatorInput(token string, req *apiv1.CreateFolderRequest) input.FolderCreator {
	return input.FolderCreator{Token: token, TenantID: canonicalID(req.GetTenantId()), ParentID: canonicalID(req.GetParentFolderId()),
		Name: req.GetName()}
}

// ToCreateFolderResponse maps the usecase output to the response.
func ToCreateFolderResponse(out *output.FolderCreator) *apiv1.CreateFolderResponse {
	return &apiv1.CreateFolderResponse{Folder: toFolder(out.Folder)}
}

// ToFolderRenamerInput maps the request and the caller's token to the usecase input.
func ToFolderRenamerInput(token string, req *apiv1.RenameFolderRequest) input.FolderRenamer {
	return input.FolderRenamer{Token: token, TenantID: canonicalID(req.GetTenantId()), FolderID: canonicalID(req.GetFolderId()),
		Name: req.GetName()}
}

// ToRenameFolderResponse maps the usecase output to the response.
func ToRenameFolderResponse(out *output.FolderRenamer) *apiv1.RenameFolderResponse {
	return &apiv1.RenameFolderResponse{Folder: toFolder(out.Folder)}
}

// ToFolderMoverInput maps the request and the caller's token to the usecase input.
func ToFolderMoverInput(token string, req *apiv1.MoveFolderRequest) input.FolderMover {
	return input.FolderMover{Token: token, TenantID: canonicalID(req.GetTenantId()), FolderID: canonicalID(req.GetFolderId()),
		DestinationID: canonicalID(req.GetDestinationFolderId())}
}

// ToMoveFolderResponse maps the usecase output to the response.
func ToMoveFolderResponse(out *output.FolderMover) *apiv1.MoveFolderResponse {
	return &apiv1.MoveFolderResponse{Folder: toFolder(out.Folder)}
}

// ToFolderDeleterInput maps the request and the caller's token to the usecase input.
func ToFolderDeleterInput(token string, req *apiv1.DeleteFolderRequest) input.FolderDeleter {
	return input.FolderDeleter{Token: token, TenantID: canonicalID(req.GetTenantId()), FolderID: canonicalID(req.GetFolderId())}
}

func toItems(items []output.Item) []*apiv1.Item {
	var res []*apiv1.Item
	for _, i := range items {
		res = append(res, &apiv1.Item{Id: i.ID, Kind: i.Kind, Name: i.Name, ContentType: i.ContentType,
			SizeBytes: int32(i.SizeBytes), // at most 20 MB
			UpdatedAt: timestamppb.New(i.UpdatedAt)})
	}
	return res
}

func toFolder(f output.Folder) *apiv1.Folder {
	res := &apiv1.Folder{Id: f.ID, Name: f.Name, Owner: &apiv1.UserRef{UserId: f.OwnerID, DisplayName: f.OwnerName},
		CreatedAt: timestamppb.New(f.CreatedAt), UpdatedAt: timestamppb.New(f.UpdatedAt), AllowedActions: f.AllowedActions}
	for _, a := range f.Ancestors {
		res.Ancestors = append(res.Ancestors, &apiv1.ItemAncestor{Id: a.ID, Name: a.Name})
	}
	return res
}
