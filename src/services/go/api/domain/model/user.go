package model

// UserStatus says whether a user may use the system.
type UserStatus string

// The statuses of a user.
const (
	UserActive      UserStatus = "active"
	UserDeactivated UserStatus = "deactivated"
)

// User is a person who signs in.
type User struct {
	ID           string
	PasswordHash string
	Status       UserStatus
}
