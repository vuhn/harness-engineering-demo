package model

import "time"

// ItemKind tells folders and documents apart. The hidden root of a tenant is
// neither, so no operation ever finds it.
type ItemKind string

// The kinds of an item.
const (
	ItemFolder   ItemKind = "folder"
	ItemDocument ItemKind = "document"
)

// ItemKey names one item of one tenant.
type ItemKey struct {
	TenantID string
	ID       string
	Kind     ItemKind
}

// Item is a folder or document that is not deleted.
type Item struct {
	ID       string
	TenantID string
	Kind     ItemKind
	Name     string
	// ContentType and SizeBytes are empty for a folder.
	ContentType string
	SizeBytes   int64
	OwnerID     string
	OwnerName   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// AuthorizedItem is an item and the caller who may act on it.
type AuthorizedItem struct {
	CallerID string
	Item     Item
}

// ItemAccess is what decides access to an item.
type ItemAccess struct {
	TenantID string
	ID       string
	Kind     ItemKind
	// ParentID is the folder it is in; empty at the top level.
	ParentID string
	OwnerID  string
}
