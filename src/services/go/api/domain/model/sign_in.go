package model

import "time"

// SignInKey is what failed sign-ins are counted by.
type SignInKey struct {
	// Username in lower case.
	Username string
	// Address of the client that asks.
	Address string
}

// SignInOutcome is how an admitted sign-in attempt ended.
type SignInOutcome int

// The ways an attempt ends.
const (
	// SignInAbandoned means no verdict on the password was reached.
	SignInAbandoned SignInOutcome = iota
	// SignInFailed means the username and password were refused.
	SignInFailed
	// SignInSucceeded means the user signed in.
	SignInSucceeded
)

// AccessToken identifies a signed-in user until it expires.
type AccessToken struct {
	Value     string
	ExpiresIn time.Duration
}
