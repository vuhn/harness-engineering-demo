package model

// AccessLock is how a unit of work takes the lock over all access data. Whoever
// changes who can do what shares it; the load of that data takes it alone.
type AccessLock int

// The ways to take the access lock.
const (
	AccessLockNone AccessLock = iota
	AccessLockShared
	AccessLockExclusive
)

// Locks are the named locks a unit of work holds to its end. After the access
// lock comes the lock of one scope: a tenant or the platform admins, never both.
type Locks struct {
	Access AccessLock
	// TenantID locks that tenant; empty locks none.
	TenantID string
	// PlatformAdmins locks the set of platform admins.
	PlatformAdmins bool
}
