package mapper

import (
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// ToPlatformAdminGranterInput maps the request and the caller's token to the
// usecase input.
func ToPlatformAdminGranterInput(token string, req *adminv1.GrantPlatformAdminRequest) input.PlatformAdminGranter {
	return input.PlatformAdminGranter{Token: token, UserID: canonicalID(req.GetUserId())}
}

// ToGrantPlatformAdminResponse maps the usecase output to the response.
func ToGrantPlatformAdminResponse(out *output.PlatformAdminGranter) *adminv1.GrantPlatformAdminResponse {
	return &adminv1.GrantPlatformAdminResponse{User: toUser(out.User)}
}

// ToPlatformAdminRevokerInput maps the request and the caller's token to the
// usecase input.
func ToPlatformAdminRevokerInput(token string, req *adminv1.RevokePlatformAdminRequest) input.PlatformAdminRevoker {
	return input.PlatformAdminRevoker{Token: token, UserID: canonicalID(req.GetUserId())}
}

// ToRevokePlatformAdminResponse maps the usecase output to the response.
func ToRevokePlatformAdminResponse(out *output.PlatformAdminRevoker) *adminv1.RevokePlatformAdminResponse {
	return &adminv1.RevokePlatformAdminResponse{User: toUser(out.User)}
}
