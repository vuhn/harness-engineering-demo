package helper

import (
	"context"
	"net"
	"net/netip"
	"strings"

	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
)

// ClientAddress is where the request came from. The gateway appends the address
// it saw to x-forwarded-for, so the last entry is the one to trust; what comes
// before it is the client's own word. A direct caller has only its connection.
// Only an IP address is taken from the header, in a copy of its own: the caller
// keeps what it is given, and must not be made to keep what a client sent.
func ClientAddress(ctx context.Context) string {
	if values := metadata.ValueFromIncomingContext(ctx, "x-forwarded-for"); len(values) > 0 {
		entries := strings.Split(values[len(values)-1], ",")
		if ip, err := netip.ParseAddr(strings.TrimSpace(entries[len(entries)-1])); err == nil {
			// a zone is free text of any length
			return ip.WithZone("").String()
		}
	}
	p, ok := peer.FromContext(ctx)
	if !ok {
		return ""
	}
	host, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		return p.Addr.String()
	}
	return host
}
