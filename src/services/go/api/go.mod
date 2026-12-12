module github.com/vuhn/harness-engineering-demo/api

go 1.26.0

require (
	github.com/go-playground/validator/v10 v10.30.6
	github.com/vuhn/harness-engineering-demo/proto/go v0.0.0
	go.uber.org/mock v0.6.0
	google.golang.org/grpc v1.86.0
)

require (
	github.com/gabriel-vasile/mimetype v1.4.16 // indirect
	github.com/go-playground/locales v0.14.2 // indirect
	github.com/go-playground/universal-translator v0.18.2 // indirect
	github.com/leodido/go-urn v1.5.0 // indirect
	golang.org/x/crypto v0.58.0 // indirect
	golang.org/x/mod v0.41.0 // indirect
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	golang.org/x/tools v0.51.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260921155816-b14227669459 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

// The stubs are shared and generated into proto/go; no service copies them.
replace github.com/vuhn/harness-engineering-demo/proto/go => ../../../../proto/go

tool go.uber.org/mock/mockgen
