package admin

import (
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
)

func toUser(u model.User) output.User {
	return output.User{
		ID:            u.ID,
		Username:      u.Username,
		DisplayName:   u.DisplayName,
		Status:        string(u.Status),
		PlatformAdmin: u.PlatformAdmin,
		CreatedAt:     u.CreatedAt,
	}
}
