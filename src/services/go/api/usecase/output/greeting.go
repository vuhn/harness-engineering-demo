// Package output holds the output value of each usecase, grouped per domain.
package output

// SayHello is the output of usecase.Greeter.SayHello.
type SayHello struct {
	Message string
}
