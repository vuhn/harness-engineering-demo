package gateway

import (
	"context"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// UnitOfWork runs business steps against the stored data as one change.
type UnitOfWork interface {
	// Do takes the locks, then runs fn with the repositories of the change. The
	// change is kept when fn returns nil and discarded otherwise, and fn's error
	// is returned as it is. A missing locked tenant is apperror.ErrNotFound and fn
	// does not run; a store failure is returned as the store
	// gave it.
	Do(ctx context.Context, locks model.Locks, fn func(ctx context.Context, repos Repositories) error) error
}

// Repositories are the stored data as one unit of work sees it.
type Repositories struct {
	AccessRecords  AccessRecordRepository
	Tenants        TenantStore
	Memberships    MembershipStore
	Users          UserRepository
	PlatformAdmins PlatformAdminStore
	Items          ItemStore
}

// AccessRecordRepository reads every record that grants access, a page at a
// time. Each method returns up to limit records after the given key, in key
// order; an empty key starts at the beginning.
type AccessRecordRepository interface {
	ListPlatformAdminIDs(ctx context.Context, afterUserID string, limit int) ([]string, error)
	ListTenantAccess(ctx context.Context, afterTenantID string, limit int) ([]model.TenantAccess, error)
	ListMemberships(ctx context.Context, after model.MembershipKey, limit int) ([]model.Membership, error)
	// ListItemAccess leaves out deleted items and the hidden roots. The kind of
	// the key is not used.
	ListItemAccess(ctx context.Context, after model.ItemKey, limit int) ([]model.ItemAccess, error)
}
