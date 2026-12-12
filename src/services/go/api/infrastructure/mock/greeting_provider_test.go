package mock_test

import (
	"context"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/infrastructure/mock"
)

func TestGreetingProvider(t *testing.T) {
	type greetingCase struct {
		want string
	}

	tests := map[string]greetingCase{
		"mock greeting": {want: "hello"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			g, err := mock.NewGreetingProvider().Greeting(context.Background())

			if err != nil || g.Text != tc.want {
				t.Fatalf("got %+v, %v; want %q", g, err, tc.want)
			}
		})
	}
}
