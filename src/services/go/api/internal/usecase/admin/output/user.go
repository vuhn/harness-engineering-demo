package output

import "time"

// User is a user as the platform admin sees them.
type User struct {
	ID            string
	Username      string
	DisplayName   string
	Status        string
	PlatformAdmin bool
	CreatedAt     time.Time
}

// UserLister is the output of admin.UserLister.ListUsers.
type UserLister struct {
	Users []User
	// NextPageToken is empty on the last page.
	NextPageToken string
}

// UserMembership is one tenant a user belongs to.
type UserMembership struct {
	TenantID     string
	TenantName   string
	TenantStatus string
	Role         string
}

// UserViewer is the output of admin.UserViewer.GetUser.
type UserViewer struct {
	User
	Memberships []UserMembership
}

// UserCreator is the output of admin.UserCreator.CreateUser.
type UserCreator struct {
	User
}

// UserEditor is the output of admin.UserEditor.EditUser.
type UserEditor struct {
	User
}

// UserDeactivator is the output of admin.UserDeactivator.DeactivateUser.
type UserDeactivator struct {
	User
}

// UserReactivator is the output of admin.UserReactivator.ReactivateUser.
type UserReactivator struct {
	User
}
