// Package input holds the input value of each usecase, grouped per domain.
package input

// SayHello is the input of usecase.Greeter.SayHello.
type SayHello struct {
	// Actor is who asks.
	Actor string
	// Name of the person to greet; optional, at most 100 characters.
	// Checked in the handler (the validate tag is only a rule declaration).
	Name string `validate:"max=100"`
}
