package main

import (
	"log/slog"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// The demo greeting is gone: nothing answers its method.
func TestSayHelloIsGone(t *testing.T) {
	srv, err := newServer(config{tokenSecret: testSecret}, stores{}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}

	err = dial(t, srv).Invoke(as(t, ""), "/vuhn.demo.api.v1.GreetingService/SayHello", &emptypb.Empty{}, &emptypb.Empty{})

	if status.Code(err) != codes.Unimplemented {
		t.Errorf("code = %v, want Unimplemented (%v)", status.Code(err), err)
	}
}
