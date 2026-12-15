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
