package mapper

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// ToUserListerInput maps the request and the caller's token to the usecase input.
func ToUserListerInput(token string, req *adminv1.ListUsersRequest) input.UserLister {
	in := input.UserLister{
		Token:     token,
		Query:     req.GetQuery(),
		PageSize:  int(req.GetPageSize()),
		PageToken: req.GetPageToken(),
	}
	if req != nil {
		in.PlatformAdmin = req.PlatformAdmin
	}
	return in
}

// ToListUsersResponse maps the usecase output to the response.
func ToListUsersResponse(out *output.UserLister) *adminv1.ListUsersResponse {
	res := &adminv1.ListUsersResponse{NextPageToken: out.NextPageToken}
	for _, u := range out.Users {
		res.Users = append(res.Users, toUser(u))
	}
	return res
}

func toUser(u output.User) *adminv1.User {
	return &adminv1.User{
		Id:            u.ID,
		Username:      u.Username,
		DisplayName:   u.DisplayName,
		Status:        u.Status,
		PlatformAdmin: u.PlatformAdmin,
		CreatedAt:     timestamppb.New(u.CreatedAt),
	}
}

// ToUserViewerInput maps the request and the caller's token to the usecase input.
func ToUserViewerInput(token string, req *adminv1.GetUserRequest) input.UserViewer {
	return input.UserViewer{Token: token, UserID: req.GetUserId()}
}

// ToGetUserResponse maps the usecase output to the response.
func ToGetUserResponse(out *output.UserViewer) *adminv1.GetUserResponse {
	res := &adminv1.GetUserResponse{User: toUser(out.User)}
	for _, m := range out.Memberships {
		res.Memberships = append(res.Memberships, &adminv1.UserMembership{
			TenantId:     m.TenantID,
			TenantName:   m.TenantName,
			TenantStatus: m.TenantStatus,
			Role:         m.Role,
		})
	}
	return res
}

// ToUserCreatorInput maps the request and the caller's token to the usecase input.
func ToUserCreatorInput(token string, req *adminv1.CreateUserRequest) input.UserCreator {
	return input.UserCreator{
		Token:       token,
		Username:    req.GetUsername(),
		DisplayName: req.GetDisplayName(),
		Password:    req.GetPassword(),
	}
}

// ToCreateUserResponse maps the usecase output to the response.
func ToCreateUserResponse(out *output.UserCreator) *adminv1.CreateUserResponse {
	return &adminv1.CreateUserResponse{User: toUser(out.User)}
}

// ToUserEditorInput maps the request and the caller's token to the usecase input.
func ToUserEditorInput(token string, req *adminv1.EditUserRequest) input.UserEditor {
	return input.UserEditor{Token: token, UserID: req.GetUserId(), DisplayName: req.GetDisplayName()}
}

// ToEditUserResponse maps the usecase output to the response.
func ToEditUserResponse(out *output.UserEditor) *adminv1.EditUserResponse {
	return &adminv1.EditUserResponse{User: toUser(out.User)}
}

// ToUserDeactivatorInput maps the request and the caller's token to the usecase
// input.
func ToUserDeactivatorInput(token string, req *adminv1.DeactivateUserRequest) input.UserDeactivator {
	return input.UserDeactivator{Token: token, UserID: canonicalID(req.GetUserId())}
}

// ToDeactivateUserResponse maps the usecase output to the response.
func ToDeactivateUserResponse(out *output.UserDeactivator) *adminv1.DeactivateUserResponse {
	return &adminv1.DeactivateUserResponse{User: toUser(out.User)}
}

// ToUserReactivatorInput maps the request and the caller's token to the usecase
// input.
func ToUserReactivatorInput(token string, req *adminv1.ReactivateUserRequest) input.UserReactivator {
	return input.UserReactivator{Token: token, UserID: canonicalID(req.GetUserId())}
}

// ToReactivateUserResponse maps the usecase output to the response.
func ToReactivateUserResponse(out *output.UserReactivator) *adminv1.ReactivateUserResponse {
	return &adminv1.ReactivateUserResponse{User: toUser(out.User)}
}
