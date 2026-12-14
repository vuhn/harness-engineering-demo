package output

import "time"

// PasswordSignIn is the output of usecase.PasswordSignIn.SignIn.
type PasswordSignIn struct {
	AccessToken string
	// ExpiresIn is how long the token stays valid.
	ExpiresIn time.Duration
}
