package helper_test

import (
	"context"
	"net"
	"strings"
	"testing"

	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"

	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
)

func TestClientAddress(t *testing.T) {
	type addressCase struct {
		forwarded []string
		peer      net.Addr
		want      string
	}

	direct := &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 5000}
	tests := map[string]addressCase{
		"the gateway's entry":            {forwarded: []string{"10.0.0.7"}, peer: direct, want: "10.0.0.7"},
		"the last entry, not the client": {forwarded: []string{"1.2.3.4, 10.0.0.7"}, peer: direct, want: "10.0.0.7"},
		"the last value":                 {forwarded: []string{"1.2.3.4", "10.0.0.7"}, peer: direct, want: "10.0.0.7"},
		"a direct caller":                {peer: direct, want: "127.0.0.1"},
		"not an address":                 {forwarded: []string{strings.Repeat("x", 100_000)}, peer: direct, want: "127.0.0.1"},
		"a zone is dropped":              {forwarded: []string{"fe80::1%" + strings.Repeat("z", 100_000)}, peer: direct, want: "fe80::1"},
		"an empty header":                {forwarded: []string{""}, peer: direct, want: "127.0.0.1"},
		"nothing known":                  {peer: &net.UnixAddr{}, want: ""},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := metadata.NewIncomingContext(context.Background(), metadata.MD{"x-forwarded-for": tc.forwarded})
			ctx = peer.NewContext(ctx, &peer.Peer{Addr: tc.peer})

			if got := helper.ClientAddress(ctx); got != tc.want {
				t.Errorf("address = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBearerToken(t *testing.T) {
	type tokenCase struct {
		values []string
		want   string
	}
	tests := map[string]tokenCase{
		"a bearer token":       {values: []string{"Bearer abc"}, want: "abc"},
		"the scheme any case":  {values: []string{"bEARER abc"}, want: "abc"},
		"no header":            {},
		"another scheme":       {values: []string{"Basic abc"}},
		"no scheme":            {values: []string{"abc"}},
		"two headers":          {values: []string{"Bearer a", "Bearer b"}},
		"a scheme and nothing": {values: []string{"Bearer "}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := metadata.NewIncomingContext(context.Background(), metadata.MD{"authorization": tc.values})

			if got := helper.BearerToken(ctx); got != tc.want {
				t.Errorf("token = %q, want %q", got, tc.want)
			}
		})
	}
}
