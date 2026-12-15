package helper_test

import (
	"testing"

	"github.com/vuhn/harness-engineering-demo/gateway/internal/handler/http/helper"
)

func TestDropHeader(t *testing.T) {
	type headerCase struct{ header string }

	tests := map[string]headerCase{
		"grpc metadata prefix": {header: "Grpc-Metadata-X-Actor"},
		"permanent header":     {header: "Cookie"},
		"custom header":        {header: "X-Actor"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if key, ok := helper.DropHeader(tc.header); ok || key != "" {
				t.Errorf("DropHeader(%q) = %q, %v, want dropped", tc.header, key, ok)
			}
		})
	}
}
