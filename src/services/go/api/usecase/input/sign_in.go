package input

// PasswordSignIn is the input of usecase.PasswordSignIn.SignIn.
type PasswordSignIn struct {
	// Username as typed; case does not matter.
	Username string `validate:"required,max=64"`
	// Password as typed.
	Password string `validate:"required,max=128"`
	// ClientAddress is where the request came from; failures are counted by it.
	ClientAddress string
}
